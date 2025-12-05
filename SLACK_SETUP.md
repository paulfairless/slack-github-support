# Slack App Setup Guide

To run this application, you need to create and configure a Slack App. This guide walks you through the process of setting up the app, obtaining the necessary tokens, and configuring the required permissions.

## 1. Create a Slack App

1. Go to [api.slack.com/apps](https://api.slack.com/apps).
2. Click **Create New App**.
3. Select **From scratch**.
4. Enter an **App Name** (e.g., "Issue Sync Bot") and select the **Development Slack Workspace** where you want to install it.
5. Click **Create App**.

## 2. Configure Permissions (Scopes)

The bot requires specific permissions to read messages, add reactions, and post updates.

1. In the left sidebar, click **OAuth & Permissions**.
2. Scroll down to **Scopes** -> **Bot Token Scopes**.
3. Click **Add an OAuth Scope** and add the following:

| Scope | Purpose |
|-------|---------|
| `chat:write` | Required to post messages and update them (FR1, FR3, FR4). |
| `reactions:write` | Required to add/remove status emojis (FR1, FR2). |
| `reactions:read` | Required to check existing reactions on a message (FR2). |
| `users:read` | Required to get the name of the user who posted a message/reaction (FR1). |
| `channels:history` | Required to receive message events (`message.channels`) and read message details (FR1). |
| `channels:read` | (Optional) May be needed for `chat.getPermalink` depending on channel privacy. |

## 3. Enable Event Subscriptions

The app needs to be notified when messages are posted or reactions are added.

1. In the left sidebar, click **Event Subscriptions**.
2. Toggle **Enable Events** to **On**.
3. **Request URL**: You will need a public URL for your local service (e.g., using `ngrok`).
   - Format: `https://<your-domain>/slack/events`
   - *Note: Slack will verify this URL by sending a challenge request, which the app is designed to handle.*
4. Scroll down to **Subscribe to bot events**.
5. Click **Add Bot User Event** and add:
   - `message.channels`: To trigger issue creation and comment sync.
   - `reaction_added`: To trigger status sync from Slack to GitHub.
6. Click **Save Changes**.

## 4. Enable Interactivity

To support the "Approve/Reject" buttons (FR4), interactivity must be enabled.

1. In the left sidebar, click **Interactivity & Shortcuts**.
2. Toggle **Interactivity** to **On**.
3. **Request URL**: Enter the URL where the app listens for button clicks.
   - Format: `https://<your-domain>/slack/interactive`
4. Click **Save Changes**.

## 5. Install App & Get Credentials

1. Go to **OAuth & Permissions**.
2. Click **Install to Workspace** (at the top).
3. Review the permissions and click **Allow**.
4. Copy the **Bot User OAuth Token** (starts with `xoxb-...`).
   - Set this as `SLACK_BOT_TOKEN` in your environment.

5. Go to **Basic Information** (left sidebar).
6. Scroll to **App Credentials**.
7. Copy the **Signing Secret**.
   - Set this as `SLACK_SIGNING_SECRET` in your environment.

## 6. Invite Bot to Channel

For the bot to see messages in the `SLACK_CHANNEL_ID` and `SLACK_APPROVAL_CHANNEL_ID` you configured, you must invite it to those channels.

1. Go to the Slack channel.
2. Type `/invite @<YourAppName>` and hit Enter.

---

### Troubleshooting `invalid_auth`

If you see `Error fetching bot user ID: invalid_auth`, check the following:
1. **Token Correctness**: Ensure `SLACK_BOT_TOKEN` starts with `xoxb-` and is copied exactly.
2. **App Installation**: Ensure you have clicked **Install to Workspace** *after* adding all scopes. If you added scopes later, you must **Reinstall** the app.
3. **Environment**: Verify the environment variable is actually set in the shell/container running the app.
