package services

import (
	"context"
	"fmt"
	"log"

	"slack-github-sync/internal/config"

	"github.com/google/go-github/v57/github"
)

type GitHubService struct {
	client *github.Client
	owner  string
	repo   string
}

func NewGitHubService() *GitHubService {
	client := github.NewClient(nil).WithAuthToken(config.GithubToken)
	return &GitHubService{
		client: client,
		owner:  config.GithubRepoOwner,
		repo:   config.GithubRepoName,
	}
}

func (s *GitHubService) CreateIssue(ctx context.Context, title, body string) (*github.Issue, error) {
	req := &github.IssueRequest{
		Title: &title,
		Body:  &body,
	}
	issue, _, err := s.client.Issues.Create(ctx, s.owner, s.repo, req)
	if err != nil {
		log.Printf("Error creating issue: %v", err)
		return nil, err
	}
	return issue, nil
}

func (s *GitHubService) AddComment(ctx context.Context, issueNumber int, body string) error {
	comment := &github.IssueComment{
		Body: &body,
	}
	_, _, err := s.client.Issues.CreateComment(ctx, s.owner, s.repo, issueNumber, comment)
	if err != nil {
		log.Printf("Error adding comment to issue %d: %v", issueNumber, err)
		return err
	}
	return nil
}

func (s *GitHubService) UpdateLabels(ctx context.Context, issueNumber int, labelsToAdd, labelsToRemove []string) error {
	// Get current labels
	issue, _, err := s.client.Issues.Get(ctx, s.owner, s.repo, issueNumber)
	if err != nil {
		return err
	}

	currentLabels := make(map[string]bool)
	for _, l := range issue.Labels {
		currentLabels[*l.Name] = true
	}

	// Remove labels
	for _, l := range labelsToRemove {
		delete(currentLabels, l)
	}

	// Add labels
	for _, l := range labelsToAdd {
		currentLabels[l] = true
	}

	// Convert back to slice
	finalLabels := make([]string, 0, len(currentLabels))
	for l := range currentLabels {
		finalLabels = append(finalLabels, l)
	}

	_, _, err = s.client.Issues.ReplaceLabelsForIssue(ctx, s.owner, s.repo, issueNumber, finalLabels)
	if err != nil {
		log.Printf("Error updating labels for issue %d: %v", issueNumber, err)
		return err
	}
	return nil
}

func (s *GitHubService) CloseIssue(ctx context.Context, issueNumber int) error {
	state := "closed"
	req := &github.IssueRequest{State: &state}
	_, _, err := s.client.Issues.Edit(ctx, s.owner, s.repo, issueNumber, req)
	if err != nil {
		log.Printf("Error closing issue %d: %v", issueNumber, err)
		return err
	}
	return nil
}

func (s *GitHubService) ReopenIssue(ctx context.Context, issueNumber int) error {
	state := "open"
	req := &github.IssueRequest{State: &state}
	_, _, err := s.client.Issues.Edit(ctx, s.owner, s.repo, issueNumber, req)
	if err != nil {
		log.Printf("Error reopening issue %d: %v", issueNumber, err)
		return err
	}
	return nil
}

func (s *GitHubService) SearchIssueBySlackTS(ctx context.Context, slackTS string) (*github.Issue, error) {
	// Note: Github search query syntax needs escaping if TS has special chars, but TS is usually numbers.
	// But it's safer to wrap in quotes.
	query := fmt.Sprintf("repo:%s/%s \"%s\" in:body", s.owner, s.repo, slackTS)
	opts := &github.SearchOptions{
		ListOptions: github.ListOptions{PerPage: 1},
	}
	result, _, err := s.client.Search.Issues(ctx, query, opts)
	if err != nil {
		log.Printf("Error searching issue for TS %s: %v", slackTS, err)
		return nil, err
	}
	if len(result.Issues) > 0 {
		return result.Issues[0], nil
	}
	return nil, nil
}
