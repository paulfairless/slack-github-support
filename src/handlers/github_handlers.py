from flask import Blueprint, request, jsonify
import hmac
import hashlib
from src import config
from src.services.sync_service import SyncService
import logging

logger = logging.getLogger(__name__)

github_bp = Blueprint('github', __name__)
sync_service = SyncService()

def verify_signature(payload_body, header_signature):
    if not config.GITHUB_WEBHOOK_SECRET:
        return True # Skip if no secret configured (dev mode)

    signature = "sha256=" + hmac.new(
        config.GITHUB_WEBHOOK_SECRET.encode('utf-8'),
        payload_body,
        hashlib.sha256
    ).hexdigest()

    return hmac.compare_digest(signature, header_signature)

@github_bp.route('/github/webhook', methods=['POST'])
def github_webhook():
    signature = request.headers.get("X-Hub-Signature-256")
    if config.GITHUB_WEBHOOK_SECRET and not verify_signature(request.get_data(), signature):
        return jsonify({"error": "Invalid signature"}), 403

    event_type = request.headers.get("X-GitHub-Event")
    payload = request.json

    if event_type == "issues":
        action = payload.get("action")
        # FR2.1: GitHub -> Slack Sync (Status/Labels)
        # Trigger: A Platform Engineer adds/removes one of the mapped Status Labels in GitHub, or closes the issue.
        if action in ["labeled", "unlabeled", "closed", "reopened"]:
            sync_service.sync_github_label_to_slack(payload)

    elif event_type == "issue_comment":
        # FR3.1: GitHub Comment -> Slack Thread
        action = payload.get("action")
        if action == "created":
            sync_service.sync_github_comment_to_slack(payload)

    return jsonify({"status": "ok"}), 200
