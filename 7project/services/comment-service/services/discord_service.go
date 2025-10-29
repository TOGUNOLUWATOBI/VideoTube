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
	ChannelID string `json:"channel_id"`
}

var (
	messagesByChannel map[string][]MessagePayload
	messagesLock      sync.RWMutex
	TopicChannelMap   map[string]string // Exportez la variable avec une majuscule
)

func init() {
	messagesByChannel = make(map[string][]MessagePayload)
	TopicChannelMap = make(map[string]string)
}

func NewDiscordService() (*DiscordService, error) {
	err := godotenv.Load()
	if err != nil {
		fmt.Println("no .env file")
	}
	token := os.Getenv("DISCORD_BOT_TOKEN")
	guildID := os.Getenv("DISCORD_GUILD_ID")

	// Charger les Channel IDs depuis le fichier .env et les mapper aux topics
	TopicChannelMap["sports"] = os.Getenv("DISCORD_SPORTS_CHANNEL_ID")
	TopicChannelMap["art"] = os.Getenv("DISCORD_ART_CHANNEL_ID")
	TopicChannelMap["gaming"] = os.Getenv("DISCORD_GAMING_CHANNEL_ID")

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

// GetTopicChannelMap retourne la map des topics aux Channel IDs
func GetTopicChannelMap() map[string]string {
	return TopicChannelMap
}

func (d *DiscordService) CreateChannelForVideo(videoTitle string) (string, error) {
	channel, err := d.Session.GuildChannelCreate(d.GuildID, videoTitle, discordgo.ChannelTypeGuildText)
	if err != nil {
		return "", fmt.Errorf("error creating channel: %v", err)
	}
	fmt.Printf("Channel created: %s (%s)\n", channel.Name, channel.ID)
	return channel.ID, nil
}

func fetchMessages(s *discordgo.Session, channelID string) ([]*discordgo.Message, error) {
	if channelID == "" {
		return nil, fmt.Errorf("channelID cannot be empty")
	}
	msgs, err := s.ChannelMessages(channelID, 10, "", "", "")
	if err != nil {
		if restErr, ok := err.(*discordgo.RESTError); ok {
			return nil, fmt.Errorf("error discord API (code %d): %s", restErr.Response.StatusCode, restErr.Message)
		}
		return nil, fmt.Errorf("error when fetching messages: %v", err)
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
		log.Println("Error fetching messages:", err)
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
			ChannelID: channelID,
		})
	}
	messagesLock.Lock()
	messagesByChannel[channelID] = payloads
	messagesLock.Unlock()
}

func GetMessagesByTopic(topic string) []MessagePayload {
	channelID := TopicChannelMap[topic]
	if channelID == "" {
		return []MessagePayload{}
	}
	messagesLock.RLock()
	defer messagesLock.RUnlock()
	return messagesByChannel[channelID]
}

func GetAllMessages() map[string][]MessagePayload {
	messagesLock.RLock()
	defer messagesLock.RUnlock()
	return messagesByChannel
}
