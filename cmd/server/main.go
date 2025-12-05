package main

import (
	"log"
	"net/http"
	"os"

	"slack-github-sync/internal/config"
	"slack-github-sync/internal/handlers"
	"slack-github-sync/internal/services"
)

func main() {
	// Log Configuration
	log.Printf("Starting Slack-GitHub Sync...")
	log.Printf("Configured Slack Channel ID: %s", config.SlackChannelID)
	log.Printf("Configured GitHub Repo: %s/%s", config.GithubRepoOwner, config.GithubRepoName)

	// Initialize Services
	ghService := services.NewGitHubService()
	slackService := services.NewSlackService()
	syncService := services.NewSyncService(ghService, slackService)

	// Initialize Handlers
	h := handlers.NewHandlers(syncService, slackService)

	// Setup Routes
	http.HandleFunc("/slack/events", h.SlackEventsHandler)
	http.HandleFunc("/slack/interactive", h.SlackInteractiveHandler)
	http.HandleFunc("/github/webhook", h.GithubWebhookHandler)
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	log.Printf("Server listening on port %s", port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatal(err)
	}
}
