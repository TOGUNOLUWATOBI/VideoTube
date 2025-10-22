package services

import (
	"fmt"
	"os"

	"github.com/bwmarrin/discordgo"
	"github.com/joho/godotenv"
)

type DiscordService struct {
	Session *discordgo.Session
	GuildID string
}

func NewDiscordService() (*DiscordService, error) {
	err := godotenv.Load()
	if err != nil {
		fmt.Println("no .env file")
	}
	token := os.Getenv("DISCORD_BOT_TOKEN")
	guildID := os.Getenv("DISCORD_GUILD_ID")
	dg, err := discordgo.New("Bot " + token)
	if err != nil {
		return nil, fmt.Errorf("error creating discord session: %w", err)
	}
	err = dg.Open()
	if err != nil {
		return nil, fmt.Errorf("error opening session: %w", err)
	}
	fmt.Println("Bot connected")
	return &DiscordService{
		Session: dg,
		GuildID: guildID,
	}, nil
}
func (d *DiscordService) CreateChannelForVideo(videoTitle string) (string, error) {
	channel, err := d.Session.GuildChannelCreate(d.GuildID, videoTitle, discordgo.ChannelTypeGuildText)
	if err != nil {
		return "", fmt.Errorf("error creating channel : %v", err)
	}
	fmt.Printf("Channel created : %s (%s)\n", channel.Name, channel.ID)
	return channel.ID, nil
}

func fetchMessages(s *discordgo.Session, channelID string) ([]*discordgo.Message, error) {
	if channelID == "" {
		return nil, fmt.Errorf("channelID cannot be empty")
	}

	msgs, err := s.ChannelMessages(channelID, 10, "", "", "")
	if err != nil {
		if restErr, ok := err.(*discordgo.RESTError); ok {
			return nil, fmt.Errorf("error discord Api (code %d) : %s", restErr.Response.StatusCode, restErr.Message)
		}
		return nil, fmt.Errorf("error when fetching messages : %v", err)
	}

	if len(msgs) == 0 {
		return msgs, nil // no messages found
	}

	return msgs, nil
}
