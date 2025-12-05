package services

import (
	"context"
	"fmt"
	"log"
	"regexp"
	"strconv"
	"strings"

	"slack-github-sync/internal/config"

	"github.com/google/go-github/v57/github"
	"github.com/slack-go/slack"
	"github.com/slack-go/slack/slackevents"
)

type SyncService struct {
	github *GitHubService
	slack  *SlackService
}

func NewSyncService(gh *GitHubService, sl *SlackService) *SyncService {
	return &SyncService{
		github: gh,
		slack:  sl,
	}
}

// FR1: Issue Creation (Slack -> GitHub)
func (s *SyncService) CreateIssueFromSlackMessage(ctx context.Context, ev *slackevents.MessageEvent) error {
	log.Printf("Processing Issue Creation for channel %s (Expected: %s)", ev.Channel, config.SlackChannelID)

	if ev.Channel != config.SlackChannelID {
		log.Println("Skipping: Channel mismatch")
		return nil
	}

	permalink, _ := s.slack.GetMessagePermalink(ev.Channel, ev.TimeStamp)
	user, _ := s.slack.GetUserInfo(ev.User)
	userName := "Unknown"
	if user != nil {
		userName = user.RealName
		if userName == "" {
			userName = user.Name
		}
	}

	lines := strings.Split(ev.Text, "\n")
	title := "Support Request"
	if len(lines) > 0 {
		title = lines[0]
	}
	if len(title) > 250 {
		title = title[:247] + "..."
	}

	body := fmt.Sprintf("%s\n\n**Metadata**\n- Requester: %s (Slack ID: %s)\n- Slack Message: %s\n- Slack Timestamp: %s",
		ev.Text, userName, ev.User, permalink, ev.TimeStamp)

	_, err := s.github.CreateIssue(ctx, title, body)
	if err != nil {
		log.Printf("Error calling GitHub CreateIssue: %v", err)
		return err
	}
	log.Println("Successfully created GitHub issue")

	return s.slack.AddReaction(ev.Channel, ev.TimeStamp, config.EmojiDefault)
}

// FR2.1: GitHub -> Slack Sync
func (s *SyncService) SyncGithubLabelToSlack(ctx context.Context, issue *github.Issue, action string, label *github.Label) error {
	body := issue.GetBody()
	re := regexp.MustCompile(`Slack Timestamp: (\d+\.\d+)`)
	matches := re.FindStringSubmatch(body)
	if len(matches) < 2 {
		log.Println("Could not find Slack Timestamp in issue body")
		return nil
	}
	slackTS := matches[1]
	channelID := config.SlackChannelID

	var newEmoji string
	if action == "closed" {
		newEmoji = config.EmojiCompleted
	} else if action == "labeled" || action == "unlabeled" || action == "reopened" {
		if issue.GetState() == "closed" {
			newEmoji = config.EmojiCompleted
		} else {
			// Determine status emoji
			for _, l := range issue.Labels {
				if e, ok := config.LabelToEmoji[*l.Name]; ok {
					newEmoji = e
					break
				}
			}
			if newEmoji == "" && issue.GetState() == "open" {
				newEmoji = config.EmojiDefault
			}
		}
	}

	if newEmoji != "" {
		s.updateSlackStatusEmoji(channelID, slackTS, newEmoji)
	}

	// Priority Sync
	s.syncPriorityIndicator(channelID, slackTS, issue.Labels)

	// Approval Required Trigger
	if action == "labeled" && label != nil && label.GetName() == config.LabelApprovalRequired {
		s.slack.PostApprovalRequest(issue.GetTitle(), issue.GetHTMLURL())
	}

	return nil
}

func (s *SyncService) updateSlackStatusEmoji(channel, ts, newEmoji string) {
	currentReactions, err := s.slack.GetMessageReactions(channel, ts)
	if err != nil {
		return
	}

	possibleEmojis := config.GetStatusEmojis()

	// Remove old emojis
	for _, emoji := range possibleEmojis {
		// Contains check
		hasEmoji := false
		for _, r := range currentReactions {
			if r == emoji {
				hasEmoji = true
				break
			}
		}
		if hasEmoji && emoji != newEmoji {
			s.slack.RemoveReaction(channel, ts, emoji)
		}
	}

	// Add new emoji if not present
	hasNew := false
	for _, r := range currentReactions {
		if r == newEmoji {
			hasNew = true
			break
		}
	}
	if !hasNew {
		s.slack.AddReaction(channel, ts, newEmoji)
	}
}

func (s *SyncService) syncPriorityIndicator(channel, ts string, labels []*github.Label) {
	var targetEmoji string
	for _, l := range labels {
		if e, ok := config.PriorityIndicators[*l.Name]; ok {
			targetEmoji = e
			break
		}
	}

	currentReactions, err := s.slack.GetMessageReactions(channel, ts)
	if err != nil {
		return
	}

	possibleEmojis := config.GetPriorityEmojis()

	for _, emoji := range possibleEmojis {
		hasEmoji := false
		for _, r := range currentReactions {
			if r == emoji {
				hasEmoji = true
				break
			}
		}
		if hasEmoji && emoji != targetEmoji {
			s.slack.RemoveReaction(channel, ts, emoji)
		}
	}

	if targetEmoji != "" {
		hasTarget := false
		for _, r := range currentReactions {
			if r == targetEmoji {
				hasTarget = true
				break
			}
		}
		if !hasTarget {
			s.slack.AddReaction(channel, ts, targetEmoji)
		}
	}
}

// FR2.2: Slack -> GitHub Sync
func (s *SyncService) SyncSlackReactionToGithub(ctx context.Context, ev *slackevents.ReactionAddedEvent) error {
	if ev.Item.Channel != config.SlackChannelID {
		return nil
	}

	reaction := ev.Reaction
	newStatusLabel, isMapped := config.EmojiToLabel[reaction]
	isCompletion := (reaction == config.EmojiCompleted)

	if !isMapped && !isCompletion {
		return nil
	}

	issue, err := s.github.SearchIssueBySlackTS(ctx, ev.Item.Timestamp)
	if err != nil || issue == nil {
		return nil
	}

	user, _ := s.slack.GetUserInfo(ev.User)
	userName := "Unknown"
	if user != nil {
		userName = user.RealName
	}

	labelsToRemove := config.GetStatusLabels()

	if isCompletion {
		if issue.GetState() != "closed" {
			s.github.CloseIssue(ctx, issue.GetNumber())
			s.github.AddComment(ctx, issue.GetNumber(), fmt.Sprintf("Status updated to Closed by %s via Slack reaction.", userName))
			s.github.UpdateLabels(ctx, issue.GetNumber(), nil, labelsToRemove)
		}
	} else {
		// Filter labels to remove (exclude the new one)
		finalLabelsToRemove := []string{}
		for _, l := range labelsToRemove {
			if l != newStatusLabel {
				finalLabelsToRemove = append(finalLabelsToRemove, l)
			}
		}

		if issue.GetState() == "closed" {
			s.github.ReopenIssue(ctx, issue.GetNumber())
		}
		s.github.UpdateLabels(ctx, issue.GetNumber(), []string{newStatusLabel}, finalLabelsToRemove)
		s.github.AddComment(ctx, issue.GetNumber(), fmt.Sprintf("Status updated to %s by %s via Slack reaction.", newStatusLabel, userName))
	}

	return nil
}

// FR3.1: Slack Thread -> GitHub Comment
func (s *SyncService) SyncSlackThreadToGithub(ctx context.Context, ev *slackevents.MessageEvent) error {
	if ev.Channel != config.SlackChannelID || ev.ThreadTimeStamp == "" {
		return nil
	}

	issue, err := s.github.SearchIssueBySlackTS(ctx, ev.ThreadTimeStamp)
	if err != nil || issue == nil {
		return nil
	}

	user, _ := s.slack.GetUserInfo(ev.User)
	userName := "Unknown"
	if user != nil {
		userName = user.RealName
	}

	commentBody := fmt.Sprintf("**Comment from Slack by %s:**\n\n%s", userName, ev.Text)
	return s.github.AddComment(ctx, issue.GetNumber(), commentBody)
}

// FR3.2: GitHub Comment -> Slack Thread
func (s *SyncService) SyncGithubCommentToSlack(ctx context.Context, issue *github.Issue, comment *github.IssueComment) error {
	body := issue.GetBody()
	re := regexp.MustCompile(`Slack Timestamp: (\d+\.\d+)`)
	matches := re.FindStringSubmatch(body)
	if len(matches) < 2 {
		return nil
	}
	slackTS := matches[1]

	commentBody := comment.GetBody()
	if strings.Contains(commentBody, "**Comment from Slack by") || strings.Contains(commentBody, "Status updated to") || strings.Contains(commentBody, "**APPROVED** by") || strings.Contains(commentBody, "**REJECTED** by") {
		return nil
	}

	userLogin := comment.User.GetLogin()
	slackMsg := fmt.Sprintf("*Comment from GitHub by %s:*\n%s", userLogin, commentBody)

	return s.slack.PostMessage(config.SlackChannelID, slackMsg, slackTS, nil)
}

// FR4: Approval
func (s *SyncService) HandleApprovalAction(ctx context.Context, payload slack.InteractionCallback) error {
	if len(payload.ActionCallback.BlockActions) == 0 {
		return nil
	}

	action := payload.ActionCallback.BlockActions[0]
	val := action.Value
	parts := strings.Split(val, ":")
	if len(parts) != 2 {
		return nil
	}

	actionType := parts[0]
	issueNumber, _ := strconv.Atoi(parts[1])
	actionUser := payload.User.Name

	issueURL := fmt.Sprintf("https://github.com/%s/%s/issues/%d", config.GithubRepoOwner, config.GithubRepoName, issueNumber)

	if actionType == "approve" {
		s.github.UpdateLabels(ctx, issueNumber, []string{config.LabelApproved}, []string{config.LabelApprovalRequired, config.LabelRejected})
		s.github.AddComment(ctx, issueNumber, fmt.Sprintf("**APPROVED** by %s via Slack.", actionUser))

		msgText := fmt.Sprintf("Issue Approved by %s", actionUser)
		blocks := []slack.Block{
			slack.NewSectionBlock(slack.NewTextBlockObject("mrkdwn", fmt.Sprintf("Issue <%s|#%d> has been *APPROVED* by %s :white_check_mark:", issueURL, issueNumber, actionUser), false, false), nil, nil),
		}
		s.slack.UpdateMessage(payload.Channel.ID, payload.Message.Timestamp, msgText, blocks)

	} else if actionType == "reject" {
		s.github.UpdateLabels(ctx, issueNumber, []string{config.LabelRejected}, []string{config.LabelApprovalRequired, config.LabelApproved})
		s.github.AddComment(ctx, issueNumber, fmt.Sprintf("**REJECTED** by %s via Slack.", actionUser))

		msgText := fmt.Sprintf("Issue Rejected by %s", actionUser)
		blocks := []slack.Block{
			slack.NewSectionBlock(slack.NewTextBlockObject("mrkdwn", fmt.Sprintf("Issue <%s|#%d> has been *REJECTED* by %s :x:", issueURL, issueNumber, actionUser), false, false), nil, nil),
		}
		s.slack.UpdateMessage(payload.Channel.ID, payload.Message.Timestamp, msgText, blocks)
	}

	return nil
}
