package config

import (
	"os"
)

// Environment Variables
var (
	SlackBotToken         = os.Getenv("SLACK_BOT_TOKEN")
	SlackSigningSecret    = os.Getenv("SLACK_SIGNING_SECRET")
	SlackChannelID        = os.Getenv("SLACK_CHANNEL_ID")
	SlackApprovalChannelID = os.Getenv("SLACK_APPROVAL_CHANNEL_ID")

	GithubToken         = os.Getenv("GITHUB_TOKEN")
	GithubRepoOwner     = os.Getenv("GITHUB_REPO_OWNER") // Need owner separate usually
	GithubRepoName      = os.Getenv("GITHUB_REPO_NAME")
	GithubWebhookSecret = os.Getenv("GITHUB_WEBHOOK_SECRET")
)

// Constants
const (
	EmojiDefault      = "memo"
	EmojiCompleted    = "white_check_mark"
	EmojiEyes         = "eyes"
	EmojiWrench       = "wrench"
	EmojiHourglass    = "hourglass_flowing_sand"
	EmojiRedCircle    = "red_circle"
	EmojiOrangeDiamond = "large_orange_diamond"
	EmojiGreenHeart   = "green_heart"

	LabelAcknowledged   = "Acknowledged"
	LabelInProgress     = "In Progress"
	LabelBlocked        = "Blocked/Waiting"
	LabelApprovalRequired = "Approval Required"
	LabelApproved       = "Approved"
	LabelRejected       = "Rejected"
	LabelP1             = "P1: High"
	LabelP2             = "P2: Medium"
	LabelP3             = "P3: Low"
)

// Mappings
var EmojiToLabel = map[string]string{
	EmojiEyes:      LabelAcknowledged,
	EmojiWrench:    LabelInProgress,
	EmojiHourglass: LabelBlocked,
}

var LabelToEmoji = map[string]string{
	LabelAcknowledged: EmojiEyes,
	LabelInProgress:   EmojiWrench,
	LabelBlocked:      EmojiHourglass,
}

var PriorityIndicators = map[string]string{
	LabelP1: EmojiRedCircle,
	LabelP2: EmojiOrangeDiamond,
	LabelP3: EmojiGreenHeart,
}

// Helper to get all status emojis
func GetStatusEmojis() []string {
	keys := make([]string, 0, len(EmojiToLabel))
	for k := range EmojiToLabel {
		keys = append(keys, k)
	}
	keys = append(keys, EmojiDefault, EmojiCompleted)
	return keys
}

// Helper to get all priority emojis
func GetPriorityEmojis() []string {
	emojis := make([]string, 0, len(PriorityIndicators))
	for _, v := range PriorityIndicators {
		emojis = append(emojis, v)
	}
	return emojis
}

// Helper to get all status labels
func GetStatusLabels() []string {
	labels := make([]string, 0, len(EmojiToLabel))
	for _, v := range EmojiToLabel {
		labels = append(labels, v)
	}
	return labels
}
