package handlers

import (
	"context"
	"encoding/json"
	"io/ioutil"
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
	body, err := ioutil.ReadAll(r.Body)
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

	eventsAPIEvent, err := slackevents.ParseEvent(json.RawMessage(body), slackevents.OptionNoVerifyToken())
	if err != nil {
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
	}

	if eventsAPIEvent.Type == slackevents.CallbackEvent {
		innerEvent := eventsAPIEvent.InnerEvent
		switch ev := innerEvent.Data.(type) {
		case *slackevents.MessageEvent:
			if ev.ThreadTimeStamp != "" {
				// Comment Sync
				if ev.BotID == "" {
					h.syncService.SyncSlackThreadToGithub(context.Background(), ev)
				}
			} else {
				// Issue Creation
				if ev.SubType == "" && ev.BotID == "" {
					h.syncService.CreateIssueFromSlackMessage(context.Background(), ev)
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
	body, err := ioutil.ReadAll(r.Body)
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
	payload, err := github.ValidatePayload(r, []byte(config.GithubWebhookSecret))
	if err != nil {
		// If secret is empty (dev), ValidatePayload might fail or we skip it.
		// If secret is set, it validates.
		if config.GithubWebhookSecret != "" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		// If secret is empty, we just read body
		// But ValidatePayload already reads body, so if it failed due to other reasons we might have issues.
		// Usually if secret is empty ValidatePayload returns error.
		// We'll just read from r.Body again? No, it's drained.
		// Validating with empty secret isn't supported by go-github helper directly usually.
		// But we assume secret is configured.
		log.Printf("Webhook validation failed: %v", err)
		// Try to read raw body if we assume dev mode without secret
		// Not implementing complex retry logic here.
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
