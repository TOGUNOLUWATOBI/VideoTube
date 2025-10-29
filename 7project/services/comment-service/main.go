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

	// Récupérer la map des topics aux Channel IDs
	topicChannelMap := services.GetTopicChannelMap()

	// Démarrer les fetchers pour chaque channel
	for _, channelID := range topicChannelMap {
		discordService.StartMessageFetcher(channelID, 50*time.Second, 10)
	}

	// Endpoint pour récupérer les messages par topic
	http.HandleFunc("/messages", middleware.EnableCORS(api.MessagesByTopicHandler))

	// Endpoint pour vérifier l'état de santé
	http.HandleFunc("/health", middleware.EnableCORS(api.HealthHandler(discordService)))

	port := os.Getenv("PORT")
	if port == "" {
		port = "18080"
	}
	fmt.Println("Server listening on :" + port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
