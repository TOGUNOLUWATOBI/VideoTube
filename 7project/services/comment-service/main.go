// main.go
package main

import (
	"comment-service/api"
	"comment-service/middleware"
	"comment-service/services"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/joho/godotenv"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		fmt.Println(".env file not found")
	}

	discordService, err := services.NewDiscordService()
	if err != nil {
		log.Fatal(err)
	}
	defer discordService.Session.Close()

	topicChannelMap := services.GetTopicChannelMap()
	videoChannels, err := services.GetAllVideoChannels()
	if err != nil {
		log.Printf("error when getting video channels: %v", err)
	} else {
		for _, vc := range videoChannels {
			log.Printf("fetcher restarted for %s (video: %s)", vc.ChannelID, vc.VideoTitle)
			discordService.StartMessageFetcher(vc.ChannelID, 5*time.Second, 10)
		}
	}
	// start fetching each channel
	for _, channelID := range topicChannelMap {
		if channelID != "" {
			discordService.StartMessageFetcher(channelID, 5*time.Second, 10)
		}
	}

	// Create a new ServeMux
	mux := http.NewServeMux()

	// API v1 endpoints with /api/v1/comment prefix
	// Endpoint to get messages
	mux.HandleFunc("/api/v1/comment/messages", middleware.EnableCORS(func(w http.ResponseWriter, r *http.Request) {
		if channelID := r.URL.Query().Get("channel_id"); channelID != "" {
			api.MessagesByChannelHandler(w, r)
		} else {
			api.MessagesByTopicHandler(w, r)
		}
	}))

	// Endpoint to create channel
	mux.HandleFunc("/api/v1/comment/create-channel", middleware.EnableCORS(api.CreateChannelHandler(discordService)))

	// Endpoint to get id from title
	mux.HandleFunc("/api/v1/comment/channel-by-title", middleware.EnableCORS(api.GetChannelByVideoTitleHandler))

	// Endpoint health
	mux.HandleFunc("/api/v1/comment/health", middleware.EnableCORS(api.HealthHandler(discordService)))

	// Also add root health endpoint for k8s probes
	mux.HandleFunc("/health", middleware.EnableCORS(api.HealthHandler(discordService)))

	// Endpoint send message
	mux.HandleFunc("/api/v1/comment/send-message", middleware.EnableCORS(api.SendMessageHandler(discordService)))

	// Prometheus metrics endpoint (no CORS needed for Prometheus scraper)
	mux.Handle("/metrics", promhttp.Handler())

	// Wrap the mux with Prometheus middleware
	handler := middleware.PrometheusMiddleware("comment-service")(mux)

	port := os.Getenv("PORT")
	if port == "" {
		port = "18080"
	}
	fmt.Println("Server listening on :" + port)
	log.Fatal(http.ListenAndServe(":"+port, handler))
}
