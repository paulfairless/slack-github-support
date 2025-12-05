import unittest
from unittest.mock import MagicMock, patch
from src.services.sync_service import SyncService
from src import config

class TestSyncService(unittest.TestCase):
    def setUp(self):
        self.mock_github = MagicMock()
        self.mock_slack = MagicMock()
        self.sync_service = SyncService(github_service=self.mock_github, slack_service=self.mock_slack)

        # Setup config constants for testing
        config.SLACK_CHANNEL_ID = "C12345"
        config.SLACK_APPROVAL_CHANNEL_ID = "CAPPROVAL"
        config.GITHUB_REPO_NAME = "owner/repo"

    def test_create_issue_from_slack_message(self):
        slack_event = {
            "channel": "C12345",
            "user": "U12345",
            "text": "Help me fix this bug",
            "ts": "1234567890.123456"
        }

        self.mock_slack.get_message_permalink.return_value = "http://slack.com/archives/C12345/p1234567890123456"
        self.mock_slack.get_user_info.return_value = {"real_name": "Test User"}

        self.sync_service.create_issue_from_slack_message(slack_event)

        self.mock_github.create_issue.assert_called_once()
        args, kwargs = self.mock_github.create_issue.call_args
        self.assertEqual(kwargs['title'], "Help me fix this bug")
        self.assertIn("**Metadata**", kwargs['body'])
        self.assertIn("Requester: Test User", kwargs['body'])

        self.mock_slack.add_reaction.assert_called_with("C12345", "1234567890.123456", config.EMOJI_DEFAULT)

    def test_sync_github_label_to_slack_status_update(self):
        # Trigger: Label Added "In Progress"
        issue_event = {
            "action": "labeled",
            "issue": {
                "body": "Some text\nSlack Timestamp: 1234567890.123456",
                "labels": [{"name": "In Progress"}],
                "state": "open"
            }
        }

        # Mock existing reactions on Slack message
        self.mock_slack.get_message.return_value = {
            "reactions": [{"name": "memo"}] # Currently Open
        }

        self.sync_service.sync_github_label_to_slack(issue_event)

        # Expect removal of 'memo' and addition of 'wrench' (In Progress)
        self.mock_slack.remove_reaction.assert_called_with("C12345", "1234567890.123456", "memo")
        self.mock_slack.add_reaction.assert_called_with("C12345", "1234567890.123456", "wrench")

    def test_sync_github_label_to_slack_priority_update(self):
        # Trigger: Label Added "P1: High"
        issue_event = {
            "action": "labeled",
            "issue": {
                "body": "Some text\nSlack Timestamp: 1234567890.123456",
                "labels": [{"name": "Acknowledged"}, {"name": "P1: High"}],
                "state": "open"
            }
        }

        self.mock_slack.get_message.return_value = {
            "reactions": [{"name": "eyes"}] # Already Acknowledged
        }

        self.sync_service.sync_github_label_to_slack(issue_event)

        # Expect addition of 'red_circle' (P1)
        self.mock_slack.add_reaction.assert_called_with("C12345", "1234567890.123456", "red_circle")

    def test_sync_slack_reaction_to_github_status_update(self):
        # Trigger: User adds :wrench: (In Progress)
        event = {
            "reaction": "wrench",
            "item": {
                "channel": "C12345",
                "ts": "1234567890.123456"
            },
            "user": "U99999"
        }

        mock_issue = MagicMock()
        mock_issue.number = 101
        mock_issue.state = "open"
        self.mock_github.search_issue_by_slack_ts.return_value = mock_issue
        self.mock_slack.get_user_info.return_value = {"real_name": "Engineer"}

        self.sync_service.sync_slack_reaction_to_github(event)

        # Expect update labels: Add "In Progress", Remove "Acknowledged", "Blocked/Waiting"
        self.mock_github.update_labels.assert_called_once()
        args, kwargs = self.mock_github.update_labels.call_args
        self.assertEqual(kwargs['labels_to_add'], ["In Progress"])
        self.assertCountEqual(kwargs['labels_to_remove'], ["Acknowledged", "Blocked/Waiting"])

        self.mock_github.add_comment.assert_called_with(101, "Status updated to In Progress by Engineer via Slack reaction.")

    def test_sync_slack_reaction_to_github_closed(self):
        # Trigger: User adds :white_check_mark:
        event = {
            "reaction": "white_check_mark",
            "item": {
                "channel": "C12345",
                "ts": "1234567890.123456"
            },
            "user": "U99999"
        }

        mock_issue = MagicMock()
        mock_issue.number = 101
        mock_issue.state = "open"
        self.mock_github.search_issue_by_slack_ts.return_value = mock_issue
        self.mock_slack.get_user_info.return_value = {"real_name": "Engineer"}

        self.sync_service.sync_slack_reaction_to_github(event)

        self.mock_github.close_issue.assert_called_with(101)
        self.mock_github.add_comment.assert_called()

    def test_sync_slack_thread_to_github_comment(self):
        slack_event = {
            "channel": "C12345",
            "text": "More info",
            "thread_ts": "1234567890.123456",
            "user": "U11111"
        }

        mock_issue = MagicMock()
        mock_issue.number = 101
        self.mock_github.search_issue_by_slack_ts.return_value = mock_issue
        self.mock_slack.get_user_info.return_value = {"real_name": "User"}

        self.sync_service.sync_slack_thread_to_github(slack_event)

        self.mock_github.add_comment.assert_called_with(101, "**Comment from Slack by User:**\n\nMore info")

    def test_approval_workflow_trigger(self):
        issue_event = {
            "action": "labeled",
            "issue": {
                "body": "Slack Timestamp: 1234567890.123456",
                "labels": [{"name": "Approval Required"}],
                "title": "Need Approval",
                "html_url": "http://github.com/owner/repo/issues/101"
            },
            "label": {"name": "Approval Required"}
        }

        self.sync_service.sync_github_label_to_slack(issue_event)

        # Verify that issue number is extracted and put into action value
        # But wait, post_approval_request calls post_message. We need to inspect post_message arguments
        self.mock_slack.post_approval_request.assert_called_with("Need Approval", "http://github.com/owner/repo/issues/101")

    def test_handle_approval_action_approve(self):
        payload = {
            "actions": [{"value": "approve:101"}],
            "user": {"username": "approver_user"},
            "channel": {"id": "CAPPROVAL"},
            "message": {"ts": "1234.5678", "blocks": []}
        }

        self.sync_service.handle_approval_action(payload)

        self.mock_github.update_labels.assert_called_with(101, labels_to_add=[config.LABEL_APPROVED], labels_to_remove=[config.LABEL_APPROVAL_REQUIRED, config.LABEL_REJECTED])
        self.mock_github.add_comment.assert_called_with(101, "**APPROVED** by approver_user via Slack.")
        self.mock_slack.client.chat_update.assert_called()


if __name__ == '__main__':
    unittest.main()
