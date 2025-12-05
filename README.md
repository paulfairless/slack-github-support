# Slack-GitHub Issue Sync

This project provides a two-way synchronization integration between Slack and GitHub Issues. It allows support requests posted in Slack to automatically create GitHub issues, and keeps status and comments in sync between the two platforms.

For a detailed overview of the system design, please see [Architecture.md](architecture.md).

## Features

- **Issue Creation**: New messages in a Slack channel create GitHub issues.
- **Status Sync**:
    - GitHub Labels -> Slack Emojis
    - Slack Emojis -> GitHub Labels/Status
- **Comment Sync**:
    - Slack Thread Replies -> GitHub Issue Comments
    - GitHub Issue Comments -> Slack Thread Replies
- **Approval Workflow**: Interactive Slack buttons for approving/rejecting critical issues.

## Prerequisites

- Go 1.21+ (for local development)
- Docker (for containerized execution)
- A Slack App with:
    - Bot Token (`chat:write`, `channels:history`, `reactions:read`, `reactions:write`, `users:read`)
    - Events Subscription enabled (subscribing to `message.channels`, `reaction_added`)
    - Interactivity enabled (for buttons)
- A GitHub App or Personal Access Token with repo permissions.

## Environment Variables

The application requires the following environment variables:

| Variable | Description |
|----------|-------------|
| `SLACK_BOT_TOKEN` | Slack Bot User OAuth Token (xoxb-...) |
| `SLACK_SIGNING_SECRET` | Slack App Signing Secret |
| `SLACK_CHANNEL_ID` | ID of the Slack channel to monitor |
| `SLACK_APPROVAL_CHANNEL_ID` | ID of the Slack channel for approval requests |
| `GITHUB_TOKEN` | GitHub Personal Access Token (PAT) |
| `GITHUB_REPO_OWNER` | Owner of the GitHub repository (e.g., "octocat") |
| `GITHUB_REPO_NAME` | Name of the GitHub repository (e.g., "Hello-World") |
| `GITHUB_WEBHOOK_SECRET` | Secret used to verify GitHub webhooks |
| `PORT` | (Optional) Port to run the server on. Default: 3000 |

## Running with Docker

1. **Build the image**:
   ```bash
   docker build -t slack-github-sync .
   ```

2. **Run the container**:
   ```bash
   docker run -d -p 3000:3000 \
     -e SLACK_BOT_TOKEN="xoxb-..." \
     -e SLACK_SIGNING_SECRET="..." \
     -e SLACK_CHANNEL_ID="..." \
     -e SLACK_APPROVAL_CHANNEL_ID="..." \
     -e GITHUB_TOKEN="..." \
     -e GITHUB_REPO_OWNER="..." \
     -e GITHUB_REPO_NAME="..." \
     -e GITHUB_WEBHOOK_SECRET="..." \
     slack-github-sync
   ```

## Local Development

1. Install dependencies:
   ```bash
   go mod download
   ```

2. Run the server:
   ```bash
   go run cmd/server/main.go
   ```

3. Run tests:
   ```bash
   go test ./...
   ```
