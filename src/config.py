import os

# Slack Configuration
SLACK_BOT_TOKEN = os.getenv("SLACK_BOT_TOKEN")
SLACK_SIGNING_SECRET = os.getenv("SLACK_SIGNING_SECRET")
SLACK_CHANNEL_ID = os.getenv("SLACK_CHANNEL_ID")
SLACK_APPROVAL_CHANNEL_ID = os.getenv("SLACK_APPROVAL_CHANNEL_ID")

# GitHub Configuration
GITHUB_TOKEN = os.getenv("GITHUB_TOKEN")
GITHUB_REPO_NAME = os.getenv("GITHUB_REPO_NAME")
GITHUB_WEBHOOK_SECRET = os.getenv("GITHUB_WEBHOOK_SECRET")

# Status Mappings (Slack Emoji <-> GitHub Status/Label)
EMOJI_TO_LABEL = {
    "eyes": "Acknowledged",
    "wrench": "In Progress",
    "hourglass_flowing_sand": "Blocked/Waiting",
}

LABEL_TO_EMOJI = {
    "Acknowledged": "eyes",
    "In Progress": "wrench",
    "Blocked/Waiting": "hourglass_flowing_sand",
}

# Special Emojis
EMOJI_DEFAULT = "memo"
EMOJI_COMPLETED = "white_check_mark"

# Special Labels
LABEL_CLOSED = "Closed"  # Not a real label, but a status
LABEL_APPROVAL_REQUIRED = "Approval Required"
LABEL_APPROVED = "Approved"
LABEL_REJECTED = "Rejected"

# Priority Labels
LABEL_P1 = "P1: High"
LABEL_P2 = "P2: Medium"
LABEL_P3 = "P3: Low"

PRIORITY_LABELS = [LABEL_P1, LABEL_P2, LABEL_P3]

# Priority Indicators
PRIORITY_INDICATORS = {
    LABEL_P1: "red_circle",
    LABEL_P2: "large_orange_diamond",
    LABEL_P3: "green_heart",
}
