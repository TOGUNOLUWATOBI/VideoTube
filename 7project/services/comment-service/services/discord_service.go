package services

import (
	"fmt"
	"log"
	"os"
	"sync"
	"time"

	"github.com/bwmarrin/discordgo"
	"github.com/joho/godotenv"
)

type DiscordService struct {
	Session *discordgo.Session
	GuildID string
}
type MessagePayload struct {
	ID        string `json:"id"`
	Author    string `json:"author"`
	Content   string `json:"content"`
	Timestamp string `json:"timestamp"`
}

var (
	messageCache     []MessagePayload
	messageCacheLock sync.RWMutex
)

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
	dg.Identify.Intents = discordgo.IntentsGuildMessages | discordgo.IntentsMessageContent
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
func (d *DiscordService) StartMessageFetcher(channelID string, interval time.Duration, limit int) {

	d.fetchAndStore(channelID, limit)

	ticker := time.NewTicker(interval)
	go func() {
		for range ticker.C {
			d.fetchAndStore(channelID, limit)
		}
	}()
}

func (d *DiscordService) fetchAndStore(channelID string, limit int) {
	msgs, err := fetchMessages(d.Session, channelID)
	if err != nil {
		log.Println("Erreur fetch messages:", err)
		return
	}

	payloads := []MessagePayload{}
	for i := len(msgs) - 1; i >= 0; i-- {
		m := msgs[i]
		if m.Author.Bot {
			continue
		}
		payloads = append(payloads, MessagePayload{
			ID:        m.ID,
			Author:    m.Author.Username,
			Content:   m.Content,
			Timestamp: m.Timestamp.String(),
		})
	}

	messageCacheLock.Lock()
	messageCache = payloads
	messageCacheLock.Unlock()
}

func GetLatestMessages() []MessagePayload {
	messageCacheLock.RLock()
	defer messageCacheLock.RUnlock()
	return messageCache
}
