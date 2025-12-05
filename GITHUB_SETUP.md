# GitHub Setup Guide

To use this application, you need to configure a GitHub repository, generate an access token, and set up a webhook.

## 1. Access Token (GITHUB_TOKEN)

The application interacts with the GitHub API to create issues, comment, and manage labels. You can use a **Personal Access Token (PAT)** or a GitHub App installation token.

### Creating a Personal Access Token (Classic)

1. Go to **Settings** -> **Developer settings** -> **Personal access tokens** -> **Tokens (classic)**.
2. Click **Generate new token (classic)**.
3. Give it a **Note** (e.g., "Slack Sync Bot").
4. Select the following **Scopes**:
   - `repo` (Full control of private repositories) - *Required for private repos*
   - `public_repo` (Access public repositories) - *If using a public repo*
   - *Note: Granular permissions are cleaner, but the `repo` scope ensures all Issue/Label/Comment operations work.*
5. Click **Generate token**.
6. **Copy the token** immediately. You will not see it again.
   - Set this as `GITHUB_TOKEN` in your environment.

## 2. Webhook Setup

GitHub needs to notify the application when issues are updated or comments are posted.

1. Go to your **Repository Settings**.
2. Click **Webhooks** in the left sidebar.
3. Click **Add webhook**.
4. **Payload URL**: Enter the public URL of your service.
   - Format: `https://<your-domain>/github/webhook`
5. **Content type**: Select `application/json`.
6. **Secret**: Enter a strong random string.
   - Set this as `GITHUB_WEBHOOK_SECRET` in your environment.
7. **Which events would you like to trigger this webhook?**
   - Select **Let me select individual events**.
   - Check **Issues** (triggers on open, close, label changes).
   - Check **Issue comments** (triggers on new comments).
8. Click **Add webhook**.

## 3. Required Labels

The application relies on specific labels to map statuses and priorities. You must create these labels in your repository if they don't exist.

| Label Name | Color (Suggestion) | Purpose |
|------------|-------------------|---------|
| `Acknowledged` | `#c5def5` (Blue) | Maps to :eyes: |
| `In Progress` | `#f9d0c4` (Orange) | Maps to :wrench: |
| `Blocked/Waiting` | `#d4c5f9` (Purple) | Maps to :hourglass_flowing_sand: |
| `Approval Required` | `#fbca04` (Yellow) | Triggers Slack approval buttons |
| `Approved` | `#0e8a16` (Green) | Applied on approval |
| `Rejected` | `#b60205` (Red) | Applied on rejection |
| `P1: High` | `#b60205` (Red) | Priority Indicator |
| `P2: Medium` | `#fbca04` (Orange) | Priority Indicator |
| `P3: Low` | `#0e8a16` (Green) | Priority Indicator |

## Environment Variables

Make sure you have these set in your `.env` or Docker environment:

- `GITHUB_TOKEN`: The PAT you generated.
- `GITHUB_REPO_OWNER`: The username or organization (e.g., `octocat`).
- `GITHUB_REPO_NAME`: The repository name (e.g., `hello-world`).
- `GITHUB_WEBHOOK_SECRET`: The secret you used in the Webhook setup.
