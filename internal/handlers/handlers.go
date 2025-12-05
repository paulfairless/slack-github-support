package handlers

import (
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/url"

	"slack-github-sync/internal/config"
	"slack-github-sync/internal/services"

	"github.com/google/go-github/v57/github"
	"github.com/slack-go/slack"
	"github.com/slack-go/slack/slackevents"
)

type Handlers struct {
	syncService  *services.SyncService
	slackService *services.SlackService
}

func NewHandlers(sync *services.SyncService, slack *services.SlackService) *Handlers {
	return &Handlers{
		syncService:  sync,
		slackService: slack,
	}
}

func (h *Handlers) SlackEventsHandler(w http.ResponseWriter, r *http.Request) {
	log.Println("Received Slack Event Request")

	body, err := io.ReadAll(r.Body)
	if err != nil {
		log.Printf("Error reading body: %v", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	sv, err := slack.NewSecretsVerifier(r.Header, config.SlackSigningSecret)
	if err != nil {
		log.Printf("Error verifying secret: %v", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	if _, err := sv.Write(body); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	if err := sv.Ensure(); err != nil {
		log.Printf("Signature verification failed: %v", err)
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	eventsAPIEvent, err := slackevents.ParseEvent(json.RawMessage(body), slackevents.OptionNoVerifyToken())
	if err != nil {
		log.Printf("Error parsing event: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	if eventsAPIEvent.Type == slackevents.URLVerification {
		var r *slackevents.ChallengeResponse
		err := json.Unmarshal(body, &r)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/plain")
		w.Write([]byte(r.Challenge))
		return
	}

	if eventsAPIEvent.Type == slackevents.CallbackEvent {
		innerEvent := eventsAPIEvent.InnerEvent
		log.Printf("Processing Inner Event Type: %T", innerEvent.Data)

		switch ev := innerEvent.Data.(type) {
		case *slackevents.MessageEvent:
			log.Printf("Message Event - Channel: %s, User: %s, BotID: %s, SubType: %s, ThreadTS: %s",
				ev.Channel, ev.User, ev.BotID, ev.SubType, ev.ThreadTimeStamp)

			if ev.ThreadTimeStamp != "" {
				// Comment Sync
				if ev.BotID == "" {
					h.syncService.SyncSlackThreadToGithub(context.Background(), ev)
				} else {
					log.Println("Skipping Comment Sync: Bot Message")
				}
			} else {
				// Issue Creation
				if ev.SubType == "" && ev.BotID == "" {
					err := h.syncService.CreateIssueFromSlackMessage(context.Background(), ev)
					if err != nil {
						log.Printf("Error creating issue: %v", err)
					}
				} else {
					log.Printf("Skipping Issue Creation: SubType='%s' (expected empty), BotID='%s' (expected empty)", ev.SubType, ev.BotID)
				}
			}
		case *slackevents.ReactionAddedEvent:
			// Status Sync
			// Filter bot events. ev.User is the user ID.
			if h.slackService.BotUserID != "" && ev.User != h.slackService.BotUserID {
				h.syncService.SyncSlackReactionToGithub(context.Background(), ev)
			}
		}
	}
}

func (h *Handlers) SlackInteractiveHandler(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	sv, err := slack.NewSecretsVerifier(r.Header, config.SlackSigningSecret)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	if _, err := sv.Write(body); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	if err := sv.Ensure(); err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	// Parse body as form
	params, err := url.ParseQuery(string(body))
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	payloadJSON := params.Get("payload")
	var payload slack.InteractionCallback
	if err := json.Unmarshal([]byte(payloadJSON), &payload); err != nil {
		log.Printf("Error unmarshalling interactive payload: %v", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	if payload.Type == slack.InteractionTypeBlockActions {
		h.syncService.HandleApprovalAction(context.Background(), payload)
	}

	w.WriteHeader(http.StatusOK)
}

func (h *Handlers) GithubWebhookHandler(w http.ResponseWriter, r *http.Request) {
	// If secret is set, we validate. If not, we fail 401 as this is critical.
	if config.GithubWebhookSecret == "" {
		log.Println("GITHUB_WEBHOOK_SECRET is not set")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	payload, err := github.ValidatePayload(r, []byte(config.GithubWebhookSecret))
	if err != nil {
		log.Printf("Webhook validation failed: %v", err)
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	event, err := github.ParseWebHook(github.WebHookType(r), payload)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	switch event := event.(type) {
	case *github.IssuesEvent:
		h.syncService.SyncGithubLabelToSlack(context.Background(), event.Issue, event.GetAction(), event.Label)
	case *github.IssueCommentEvent:
		if event.GetAction() == "created" {
			h.syncService.SyncGithubCommentToSlack(context.Background(), event.Issue, event.Comment)
		}
	}
}
