from github import Github, GithubException
from src import config
import logging

logger = logging.getLogger(__name__)

class GitHubService:
    def __init__(self, token=None, repo_name=None):
        self.token = token or config.GITHUB_TOKEN
        self.repo_name = repo_name or config.GITHUB_REPO_NAME
        self.github = Github(self.token)
        self._repo = None

    @property
    def repo(self):
        if not self._repo:
            self._repo = self.github.get_repo(self.repo_name)
        return self._repo

    def create_issue(self, title, body, labels=None):
        """Creates a new issue in the repository."""
        if labels is None:
            labels = []
        try:
            issue = self.repo.create_issue(title=title, body=body, labels=labels)
            return issue
        except GithubException as e:
            logger.error(f"Error creating issue: {e}")
            raise

    def get_issue(self, issue_number):
        """Retrieves an issue by its number."""
        try:
            return self.repo.get_issue(issue_number)
        except GithubException as e:
            logger.error(f"Error getting issue {issue_number}: {e}")
            raise

    def add_comment(self, issue_number, body):
        """Adds a comment to an issue."""
        try:
            issue = self.get_issue(issue_number)
            return issue.create_comment(body)
        except GithubException as e:
            logger.error(f"Error adding comment to issue {issue_number}: {e}")
            raise

    def update_labels(self, issue_number, labels_to_add=None, labels_to_remove=None):
        """Updates labels for an issue."""
        try:
            issue = self.get_issue(issue_number)
            current_labels = [l.name for l in issue.get_labels()]

            new_labels = set(current_labels)
            if labels_to_remove:
                for label in labels_to_remove:
                    if label in new_labels:
                        new_labels.remove(label)

            if labels_to_add:
                for label in labels_to_add:
                    new_labels.add(label)

            issue.set_labels(*list(new_labels))
            return issue
        except GithubException as e:
            logger.error(f"Error updating labels for issue {issue_number}: {e}")
            raise

    def close_issue(self, issue_number):
        """Closes an issue."""
        try:
            issue = self.get_issue(issue_number)
            issue.edit(state="closed")
            return issue
        except GithubException as e:
            logger.error(f"Error closing issue {issue_number}: {e}")
            raise

    def reopen_issue(self, issue_number):
        """Reopens an issue."""
        try:
            issue = self.get_issue(issue_number)
            issue.edit(state="open")
            return issue
        except GithubException as e:
            logger.error(f"Error reopening issue {issue_number}: {e}")
            raise

    def search_issue_by_slack_ts(self, slack_ts):
        """
        Searches for an issue that corresponds to a Slack message timestamp.
        Assumes the Slack timestamp is stored in the issue body or metadata.
        For simplicity, this might search for the timestamp in the body.
        A better approach would be to store a mapping, but for now we search.
        """
        # Note: Github search has rate limits and latency.
        # Ideally, we would store the issue number <-> slack ts mapping in a DB.
        # But per requirements "Capture Metadata: ... in the issue body or metadata",
        # we can search.
        query = f"repo:{self.repo_name} \"{slack_ts}\" in:body"
        issues = self.github.search_issues(query)
        if issues.totalCount > 0:
            return issues[0]
        return None
