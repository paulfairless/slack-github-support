from src import config
from src.services.github_service import GitHubService
from src.services.slack_service import SlackService
import logging
import re

logger = logging.getLogger(__name__)

class SyncService:
    def __init__(self, github_service: GitHubService = None, slack_service: SlackService = None):
        self.github = github_service or GitHubService()
        self.slack = slack_service or SlackService()

    def create_issue_from_slack_message(self, slack_event):
        """
        FR1: Issue Creation (Slack -> GitHub)
        """
        channel_id = slack_event.get("channel")
        user_id = slack_event.get("user")
        text = slack_event.get("text")
        ts = slack_event.get("ts")

        # Verify it's the correct channel
        if channel_id != config.SLACK_CHANNEL_ID:
            return

        # Get permalink
        permalink = self.slack.get_message_permalink(channel_id, ts)

        # Get User Info
        user_info = self.slack.get_user_info(user_id)
        user_name = user_info.get("real_name") or user_info.get("name")

        # Prepare Issue Title and Body
        lines = text.split('\n')
        title = lines[0] if lines else "Support Request"
        # Truncate title if too long (optional, but good practice)
        if len(title) > 250:
             title = title[:247] + "..."

        body = f"{text}\n\n**Metadata**\n- Requester: {user_name} (Slack ID: {user_id})\n- Slack Message: {permalink}\n- Slack Timestamp: {ts}"

        # Create GitHub Issue
        issue = self.github.create_issue(title=title, body=body)

        # Default Status/Emoji
        self.slack.add_reaction(channel_id, ts, config.EMOJI_DEFAULT)

        return issue

    def sync_github_label_to_slack(self, issue_event):
        """
        FR2.1: GitHub -> Slack Sync
        """
        action = issue_event.get("action")
        issue = issue_event.get("issue")
        if not issue:
            return

        # Find Slack TS from Issue Body
        body = issue.get("body", "")
        match = re.search(r"Slack Timestamp: (\d+\.\d+)", body)
        if not match:
            logger.warning("Could not find Slack Timestamp in issue body.")
            return
        slack_ts = match.group(1)
        channel_id = config.SLACK_CHANNEL_ID # Assuming single channel for now

        # Determine new status emoji
        new_emoji = None

        if action == "closed":
             new_emoji = config.EMOJI_COMPLETED
        elif action in ["labeled", "unlabeled", "reopened"]:
            if issue.get("state") == "closed":
                 new_emoji = config.EMOJI_COMPLETED
            else:
                # Check current labels
                labels = [l["name"] for l in issue.get("labels", [])]

                # Priority Sync
                priority_emoji = None
                for label in labels:
                    if label in config.PRIORITY_INDICATORS:
                        priority_emoji = config.PRIORITY_INDICATORS[label]

                # Status Sync
                status_label = None
                for label in labels:
                    if label in config.LABEL_TO_EMOJI:
                        status_label = label
                        break # Take the first matching status label

                if status_label:
                    new_emoji = config.LABEL_TO_EMOJI[status_label]
                else:
                     if issue.get("state") == "open":
                         new_emoji = config.EMOJI_DEFAULT

        # If we have a target emoji to set (status)
        if new_emoji:
            self._update_slack_status_emoji(channel_id, slack_ts, new_emoji)

        self._sync_priority_indicator(channel_id, slack_ts, issue.get("labels", []))

        # Check for Approval Required
        if action == "labeled" and issue_event.get("label", {}).get("name") == config.LABEL_APPROVAL_REQUIRED:
            self.check_approval_required(issue)


    def _update_slack_status_emoji(self, channel, ts, new_emoji):
        # Remove all possible status emojis
        possible_emojis = list(config.EMOJI_TO_LABEL.keys()) + [config.EMOJI_DEFAULT, config.EMOJI_COMPLETED]

        message = self.slack.get_message(channel, ts)
        if not message:
            return

        current_reactions = [r["name"] for r in message.get("reactions", [])]

        for emoji in possible_emojis:
            if emoji in current_reactions and emoji != new_emoji:
                self.slack.remove_reaction(channel, ts, emoji)

        if new_emoji not in current_reactions:
            self.slack.add_reaction(channel, ts, new_emoji)


    def _sync_priority_indicator(self, channel, ts, labels):
        # Determine correct priority emoji
        target_priority_emoji = None
        label_names = [l["name"] for l in labels]

        for p_label, p_emoji in config.PRIORITY_INDICATORS.items():
            if p_label in label_names:
                target_priority_emoji = p_emoji
                break

        # Remove other priority emojis
        message = self.slack.get_message(channel, ts)
        if not message:
            return
        current_reactions = [r["name"] for r in message.get("reactions", [])]

        for p_emoji in config.PRIORITY_INDICATORS.values():
            if p_emoji in current_reactions and p_emoji != target_priority_emoji:
                self.slack.remove_reaction(channel, ts, p_emoji)

        if target_priority_emoji and target_priority_emoji not in current_reactions:
            self.slack.add_reaction(channel, ts, target_priority_emoji)


    def sync_slack_reaction_to_github(self, event):
        """
        FR2.2: Slack -> GitHub Sync
        """
        reaction = event.get("reaction")
        item = event.get("item")
        channel = item.get("channel")
        ts = item.get("ts")
        user_id = event.get("user")

        if channel != config.SLACK_CHANNEL_ID:
            return

        # Check if it's a mapped status emoji
        new_status_label = config.EMOJI_TO_LABEL.get(reaction)
        is_completion = (reaction == config.EMOJI_COMPLETED)

        if not new_status_label and not is_completion:
            return

        # Find the Issue
        issue = self.github.search_issue_by_slack_ts(ts)
        if not issue:
            logger.warning(f"No issue found for Slack TS {ts}")
            return

        user_info = self.slack.get_user_info(user_id)
        user_name = user_info.get("real_name") or user_info.get("name")

        # Logic:
        # Remove Old Labels: Remove any conflicting Status Labels
        labels_to_remove = []
        possible_status_labels = list(config.EMOJI_TO_LABEL.values())

        if is_completion:
            # Close the issue
            if issue.state != "closed":
                self.github.close_issue(issue.number)
                self.github.add_comment(issue.number, f"Status updated to Closed by {user_name} via Slack reaction.")

                # Also remove status labels for cleanliness
                self.github.update_labels(issue.number, labels_to_remove=possible_status_labels)
        else:
            # Apply new status label
            # Remove other status labels
            for label in possible_status_labels:
                if label != new_status_label:
                    labels_to_remove.append(label)

            # If issue is closed, reopen it
            if issue.state == "closed":
                self.github.reopen_issue(issue.number)

            self.github.update_labels(issue.number, labels_to_add=[new_status_label], labels_to_remove=labels_to_remove)
            self.github.add_comment(issue.number, f"Status updated to {new_status_label} by {user_name} via Slack reaction.")


    def sync_slack_thread_to_github(self, slack_event):
        """
        FR3.1: Slack Thread -> GitHub Comment
        """
        channel = slack_event.get("channel")
        text = slack_event.get("text")
        thread_ts = slack_event.get("thread_ts")
        user_id = slack_event.get("user")

        if channel != config.SLACK_CHANNEL_ID or not thread_ts:
            return # Must be in thread

        # Find Issue by thread_ts (which is the original message ts)
        issue = self.github.search_issue_by_slack_ts(thread_ts)
        if not issue:
             # Might be just a random thread in channel, ignore
             return

        user_info = self.slack.get_user_info(user_id)
        user_name = user_info.get("real_name") or user_info.get("name")

        comment_body = f"**Comment from Slack by {user_name}:**\n\n{text}"
        self.github.add_comment(issue.number, comment_body)


    def sync_github_comment_to_slack(self, comment_event):
        """
        FR3.1: GitHub Comment -> Slack Thread
        """
        # Trigger: a comment is added to the GitHub Issue.
        # Action: Comments added to the GitHub Issue must be posted as replies in the corresponding Slack thread

        if comment_event.get("action") != "created":
            return

        issue = comment_event.get("issue")
        comment = comment_event.get("comment")

        if not issue or not comment:
            return

        # Find Slack TS
        body = issue.get("body", "")
        match = re.search(r"Slack Timestamp: (\d+\.\d+)", body)
        if not match:
            return
        slack_ts = match.group(1)

        # Check if the comment originated from Slack to avoid loops
        if "**Comment from Slack by" in comment.get("body", "") or "Status updated to" in comment.get("body", ""):
            return

        user_login = comment.get("user", {}).get("login", "Unknown")
        comment_body = comment.get("body", "")

        slack_message = f"*Comment from GitHub by {user_login}:*\n{comment_body}"

        self.slack.post_message(config.SLACK_CHANNEL_ID, slack_message, thread_ts=slack_ts)

    def check_approval_required(self, issue):
        """
        FR4.2: Approval Workflow - Trigger
        """
        # If the Approval Required label is added...
        labels = [l["name"] for l in issue.get("labels", [])]
        if config.LABEL_APPROVAL_REQUIRED in labels:
            # Trigger automated message to Approval Group in Slack
            self.slack.post_approval_request(issue.get("title"), issue.get("html_url"))

    def handle_approval_action(self, payload):
        """
        FR4.2: Approval Workflow - Action (Approve/Reject)
        """
        actions = payload.get("actions", [])
        if not actions:
            return

        action_value = actions[0].get("value")
        action_user = payload.get("user", {}).get("username") # or name/id

        # Parse value: "approve:123" or "reject:123"
        if ":" not in action_value:
             logger.error(f"Invalid action value: {action_value}")
             return

        action_type, issue_number_str = action_value.split(":")
        issue_number = int(issue_number_str)

        message = payload.get("message", {})

        # We need issue url for the final update message (optional, but nice)
        # We can reconstruct it roughly if we don't have it, or parse it again.
        # But we already have the issue number.
        issue_url = f"https://github.com/{config.GITHUB_REPO_NAME}/issues/{issue_number}" # Approximation

        if action_type == "approve":
            self.github.update_labels(issue_number, labels_to_add=[config.LABEL_APPROVED], labels_to_remove=[config.LABEL_APPROVAL_REQUIRED, config.LABEL_REJECTED])
            self.github.add_comment(issue_number, f"**APPROVED** by {action_user} via Slack.")
            # Update Slack message to show Approved state
            self.slack.client.chat_update(
                channel=payload.get("channel", {}).get("id"),
                ts=message.get("ts"),
                text=f"Issue Approved by {action_user}",
                blocks=[{
                    "type": "section",
                    "text": {"type": "mrkdwn", "text": f"Issue <{issue_url}|#{issue_number}> has been *APPROVED* by {action_user} :white_check_mark:"}
                }]
            )

        elif action_type == "reject":
            self.github.update_labels(issue_number, labels_to_add=[config.LABEL_REJECTED], labels_to_remove=[config.LABEL_APPROVAL_REQUIRED, config.LABEL_APPROVED])
            self.github.add_comment(issue_number, f"**REJECTED** by {action_user} via Slack.")

            self.slack.client.chat_update(
                channel=payload.get("channel", {}).get("id"),
                ts=message.get("ts"),
                text=f"Issue Rejected by {action_user}",
                blocks=[{
                    "type": "section",
                    "text": {"type": "mrkdwn", "text": f"Issue <{issue_url}|#{issue_number}> has been *REJECTED* by {action_user} :x:"}
                }]
            )
