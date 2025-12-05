from flask import Blueprint, request, jsonify
from slack_sdk.signature import SignatureVerifier
from src import config
from src.services.sync_service import SyncService
import logging
import json

logger = logging.getLogger(__name__)

slack_bp = Blueprint('slack', __name__)
verifier = SignatureVerifier(config.SLACK_SIGNING_SECRET)
sync_service = SyncService()

@slack_bp.route('/slack/events', methods=['POST'])
def slack_events():
    if not verifier.is_valid_request(request.get_data(), request.headers):
        return jsonify({"error": "Invalid signature"}), 403

    data = request.json

    # URL Verification
    if data.get("type") == "url_verification":
        return jsonify({"challenge": data.get("challenge")})

    event = data.get("event", {})
    event_type = event.get("type")

    # Handle retries (optional)
    if request.headers.get("X-Slack-Retry-Num"):
        return jsonify({"status": "ok"}), 200

    if event_type == "message":
        # Check if it's a top-level message (no thread_ts) or a reply
        if "thread_ts" in event:
            # It's a reply in a thread -> Sync Comment (FR3)
            # Ensure it's not a bot message (to avoid loops)
            if not event.get("bot_id"):
                 sync_service.sync_slack_thread_to_github(event)
        else:
            # It's a new message -> Create Issue (FR1)
            # Ensure it's not a bot message and it is in the correct channel
            # Also subtypes like 'message_changed' should be ignored or handled differently
            if not event.get("subtype") and not event.get("bot_id"):
                sync_service.create_issue_from_slack_message(event)

    elif event_type == "reaction_added":
        # Slack -> GitHub Status Sync (FR2.2)
        # Ensure it's not a bot
        # The user field in reaction_added is the user who reacted.

        # sync_service.slack is initialized, and should have bot_user_id
        bot_id = sync_service.slack.bot_user_id

        if event.get("user") != bot_id:
             sync_service.sync_slack_reaction_to_github(event)

    return jsonify({"status": "ok"}), 200

@slack_bp.route('/slack/interactive', methods=['POST'])
def slack_interactive():
    # Verify signature
    if not verifier.is_valid_request(request.get_data(), request.headers):
        return jsonify({"error": "Invalid signature"}), 403

    payload = json.loads(request.form["payload"])

    if payload.get("type") == "block_actions":
        action_id = payload["actions"][0]["action_id"]
        if action_id in ["approve_issue", "reject_issue"]:
            sync_service.handle_approval_action(payload)

    return jsonify({"status": "ok"}), 200
