from slack_sdk import WebClient
from slack_sdk.errors import SlackApiError
from src import config
import logging
import re

logger = logging.getLogger(__name__)

class SlackService:
    def __init__(self, token=None):
        self.token = token or config.SLACK_BOT_TOKEN
        self.client = WebClient(token=self.token)
        self.bot_user_id = None
        self._fetch_bot_user_id()

    def _fetch_bot_user_id(self):
        try:
            auth_test = self.client.auth_test()
            self.bot_user_id = auth_test["user_id"]
        except SlackApiError as e:
            logger.warning(f"Could not fetch bot user ID: {e}")

    def post_message(self, channel, text, thread_ts=None, blocks=None):
        """Posts a message to a Slack channel."""
        try:
            response = self.client.chat_postMessage(
                channel=channel,
                text=text,
                thread_ts=thread_ts,
                blocks=blocks
            )
            return response
        except SlackApiError as e:
            logger.error(f"Error posting message: {e}")
            raise

    def add_reaction(self, channel, timestamp, name):
        """Adds a reaction to a message."""
        try:
            self.client.reactions_add(
                channel=channel,
                timestamp=timestamp,
                name=name
            )
        except SlackApiError as e:
            if e.response["error"] == "already_reacted":
                pass # Ignore if already reacted
            else:
                logger.error(f"Error adding reaction: {e}")
                raise

    def remove_reaction(self, channel, timestamp, name):
        """Removes a reaction from a message."""
        try:
            self.client.reactions_remove(
                channel=channel,
                timestamp=timestamp,
                name=name
            )
        except SlackApiError as e:
            if e.response["error"] == "no_reaction":
                pass
            else:
                logger.error(f"Error removing reaction: {e}")
                raise

    def get_message_permalink(self, channel, message_ts):
        """Gets the permalink for a message."""
        try:
            response = self.client.chat_getPermalink(
                channel=channel,
                message_ts=message_ts
            )
            return response["permalink"]
        except SlackApiError as e:
            logger.error(f"Error getting permalink: {e}")
            raise

    def get_user_info(self, user_id):
        """Gets user info."""
        try:
            response = self.client.users_info(user=user_id)
            return response["user"]
        except SlackApiError as e:
            logger.error(f"Error getting user info: {e}")
            raise

    def get_message(self, channel, message_ts):
        """Retrieves a message history to find specific message details (like existing reactions)."""
        # conversations.history is needed to get reactions on a message if we don't have them
        try:
            # Note: history method returns a list of messages. We want just one.
            # providing latest=ts and inclusive=True *might* work but 'history' is generally for fetching multiple.
            # conversations.history works for public channels.
            response = self.client.conversations_history(
                channel=channel,
                latest=message_ts,
                inclusive=True,
                limit=1
            )
            if response["messages"]:
                return response["messages"][0]
            return None
        except SlackApiError as e:
            logger.error(f"Error getting message: {e}")
            raise

    def post_approval_request(self, issue_title, issue_url):
        """Posts an approval request to the approval channel."""
        if not config.SLACK_APPROVAL_CHANNEL_ID:
            logger.warning("SLACK_APPROVAL_CHANNEL_ID not set")
            return

        # Extract issue number for value
        match = re.search(r"/issues/(\d+)", issue_url)
        issue_number = match.group(1) if match else "unknown"

        blocks = [
            {
                "type": "section",
                "text": {
                    "type": "mrkdwn",
                    "text": f"*Approval Required* for issue: <{issue_url}|{issue_title}>"
                }
            },
            {
                "type": "actions",
                "elements": [
                    {
                        "type": "button",
                        "text": {
                            "type": "plain_text",
                            "text": "Approve",
                            "emoji": True
                        },
                        "style": "primary",
                        "value": f"approve:{issue_number}",
                        "action_id": "approve_issue"
                    },
                    {
                        "type": "button",
                        "text": {
                            "type": "plain_text",
                            "text": "Reject",
                            "emoji": True
                        },
                        "style": "danger",
                        "value": f"reject:{issue_number}",
                        "action_id": "reject_issue"
                    }
                ]
            }
        ]

        return self.post_message(
            channel=config.SLACK_APPROVAL_CHANNEL_ID,
            text=f"Approval Required for {issue_title}",
            blocks=blocks
        )
