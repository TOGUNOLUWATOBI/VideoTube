package main

import (
	"comment-service/services"
	"fmt"

	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		fmt.Println(".env file not found")
	}

	discordService, err := services.NewDiscordService()
	if err != nil {
		panic(err)
	}
	defer discordService.Session.Close()
	// Example
	channelID, err := discordService.CreateChannelForVideo("test-video-1")
	if err != nil {
		panic(err)
	}
	fmt.Println("channel ID :", channelID)
	select {} // keep open
}
