# System Architecture

This project implements a two-way synchronization service between a dedicated Slack channel and a GitHub repository.

## Components

The application is written in Go and structured as follows:

### 1. HTTP Handlers (`internal/handlers`)
These components handle incoming HTTP requests from Slack (Events API, Interactivity) and GitHub (Webhooks).

- **SlackEventsHandler**: Verifies requests using the Slack Signing Secret and routes events (Messages, Reactions) to the Sync Service.
- **SlackInteractiveHandler**: Handles interactive components like buttons (Approval Workflow).
- **GithubWebhookHandler**: Verifies requests using the GitHub Webhook Secret and routes events (Issues, Comments) to the Sync Service.

### 2. Services (`internal/services`)
This layer contains the core business logic and external API interactions.

- **SyncService**: The orchestrator. It receives events from handlers and decides what actions to take.
  - *FR1*: Creates GitHub Issues from Slack Messages.
  - *FR2*: Syncs Status (Slack Emojis <-> GitHub Labels).
  - *FR3*: Syncs Comments (Slack Threads <-> GitHub Comments).
  - *FR4*: Manages Approval Workflows.

- **SlackService**: A wrapper around the `slack-go` library. Handles low-level API calls to Slack (Post Message, Add Reaction, Get User Info).
- **GitHubService**: A wrapper around the `google/go-github` library. Handles low-level API calls to GitHub (Create Issue, Update Labels, Add Comment).

### 3. Configuration (`internal/config`)
Manages environment variables and constants (Emoji mappings, Label definitions).

## Data Flow

### Slack -> GitHub
1. **User posts a message**: Slack sends an event to `/slack/events`.
2. **Handler**: Verifies signature, parses event.
3. **SyncService**: Formats issue body with metadata (Requester, Permalink).
4. **GitHubService**: calls GitHub API to create an issue.
5. **SlackService**: Adds a default emoji (:memo:) to the Slack message.

### GitHub -> Slack
1. **Issue updated (Label change/Close)**: GitHub sends a webhook to `/github/webhook`.
2. **Handler**: Verifies signature, parses payload.
3. **SyncService**: Parses the Slack Timestamp from the issue body.
4. **SyncService**: Determines the correct emoji based on the new label/status.
5. **SlackService**: Updates the Slack message reactions (removes old, adds new).

## Deployment

The application runs as a single HTTP server listening on a configurable port (default 3000). It is stateless, relying on the metadata stored in GitHub Issue bodies (Slack Timestamp) to maintain the link between the two systems.
