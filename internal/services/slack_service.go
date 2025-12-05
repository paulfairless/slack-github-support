package services

import (
	"fmt"
	"log"
	"regexp"

	"slack-github-sync/internal/config"

	"github.com/slack-go/slack"
)

type SlackService struct {
	client    *slack.Client
	BotUserID string
}

func NewSlackService() *SlackService {
	client := slack.New(config.SlackBotToken)

	// Fetch Bot User ID
	authTest, err := client.AuthTest()
	botUserID := ""
	if err != nil {
		log.Printf("Error fetching bot user ID: %v", err)
	} else {
		botUserID = authTest.UserID
	}

	return &SlackService{
		client:    client,
		BotUserID: botUserID,
	}
}

func (s *SlackService) PostMessage(channel, text string, threadTS string, blocks []slack.Block) error {
	opts := []slack.MsgOption{
		slack.MsgOptionText(text, false),
	}
	if threadTS != "" {
		opts = append(opts, slack.MsgOptionTS(threadTS))
	}
	if len(blocks) > 0 {
		opts = append(opts, slack.MsgOptionBlocks(blocks...))
	}

	_, _, err := s.client.PostMessage(channel, opts...)
	if err != nil {
		log.Printf("Error posting message to channel %s: %v", channel, err)
		return err
	}
	return nil
}

func (s *SlackService) UpdateMessage(channel, ts, text string, blocks []slack.Block) error {
    opts := []slack.MsgOption{
        slack.MsgOptionText(text, false),
    }
    if len(blocks) > 0 {
        opts = append(opts, slack.MsgOptionBlocks(blocks...))
    }

    _, _, _, err := s.client.UpdateMessage(channel, ts, opts...)
    if err != nil {
        log.Printf("Error updating message %s in channel %s: %v", ts, channel, err)
        return err
    }
    return nil
}

func (s *SlackService) AddReaction(channel, timestamp, name string) error {
	err := s.client.AddReaction(name, slack.ItemRef{
		Channel:   channel,
		Timestamp: timestamp,
	})
	if err != nil {
		if err.Error() == "already_reacted" {
			return nil
		}
		log.Printf("Error adding reaction %s: %v", name, err)
		return err
	}
	return nil
}

func (s *SlackService) RemoveReaction(channel, timestamp, name string) error {
	err := s.client.RemoveReaction(name, slack.ItemRef{
		Channel:   channel,
		Timestamp: timestamp,
	})
	if err != nil {
		if err.Error() == "no_reaction" {
			return nil
		}
		log.Printf("Error removing reaction %s: %v", name, err)
		return err
	}
	return nil
}

func (s *SlackService) GetMessagePermalink(channel, messageTS string) (string, error) {
	permalink, err := s.client.GetPermalink(&slack.PermalinkParameters{
		Channel: channel,
		Ts:      messageTS,
	})
	if err != nil {
		log.Printf("Error getting permalink: %v", err)
		return "", err
	}
	return permalink, nil
}

func (s *SlackService) GetUserInfo(userID string) (*slack.User, error) {
	user, err := s.client.GetUserInfo(userID)
	if err != nil {
		log.Printf("Error getting user info for %s: %v", userID, err)
		return nil, err
	}
	return user, nil
}

func (s *SlackService) GetMessageReactions(channel, messageTS string) ([]string, error) {
	// Get reactions using GetReactions API (cleaner than history)
	reactions, err := s.client.GetReactions(slack.ItemRef{
		Channel:   channel,
		Timestamp: messageTS,
	}, slack.GetReactionsParameters{Full: true})

	if err != nil {
		log.Printf("Error getting reactions: %v", err)
		return nil, err
	}

	names := make([]string, 0, len(reactions))
	for _, r := range reactions {
		names = append(names, r.Name)
	}
	return names, nil
}

func (s *SlackService) PostApprovalRequest(issueTitle, issueURL string) error {
	if config.SlackApprovalChannelID == "" {
		log.Println("SLACK_APPROVAL_CHANNEL_ID not set")
		return nil
	}

	// Extract issue number
	re := regexp.MustCompile(`/issues/(\d+)`)
	matches := re.FindStringSubmatch(issueURL)
	issueNumber := "unknown"
	if len(matches) > 1 {
		issueNumber = matches[1]
	}

	text := fmt.Sprintf("*Approval Required* for issue: <%s|%s>", issueURL, issueTitle)

	approveBtn := slack.NewButtonBlockElement("approve_issue", fmt.Sprintf("approve:%s", issueNumber), slack.NewTextBlockObject("plain_text", "Approve", true, false))
	approveBtn.Style = slack.StylePrimary

	rejectBtn := slack.NewButtonBlockElement("reject_issue", fmt.Sprintf("reject:%s", issueNumber), slack.NewTextBlockObject("plain_text", "Reject", true, false))
	rejectBtn.Style = slack.StyleDanger

	blocks := []slack.Block{
		slack.NewSectionBlock(slack.NewTextBlockObject("mrkdwn", text, false, false), nil, nil),
		slack.NewActionBlock("approval_actions", approveBtn, rejectBtn),
	}

	return s.PostMessage(config.SlackApprovalChannelID, fmt.Sprintf("Approval Required for %s", issueTitle), "", blocks)
}
