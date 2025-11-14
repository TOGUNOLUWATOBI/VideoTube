package services

import (
	"comment-service/database"
	"comment-service/models"
	"comment-service/secrets"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/bwmarrin/discordgo"
	"github.com/joho/godotenv"
	"gorm.io/gorm"
)

var (
	db               *gorm.DB
	videoChannelLock sync.RWMutex
)
var (
	activeFetchers   map[string]bool
	activeFetchersMu sync.Mutex
)

// GetMessagesByChannel returns an empty slice if no messages exist for that channel
func GetMessagesByChannel(channelID string) []MessagePayload {
	messagesLock.RLock()
	defer messagesLock.RUnlock()
	if msgs, ok := messagesByChannel[channelID]; ok && msgs != nil {
		return msgs
	}
	return []MessagePayload{}
}

func init() {
	messagesByChannel = make(map[string][]MessagePayload)
	TopicChannelMap = make(map[string]string)
	activeFetchers = make(map[string]bool)
	var err error
	err = godotenv.Load()
	if err != nil {
		fmt.Println("no .env file")
	}

	dsn := strings.TrimSpace(secrets.GetSecret("comment-database-url", "DATABASE_URL", ""))
	if dsn == "" {
		log.Fatal("DATABASE_URL is required but not set")
	}
	db, err = database.Init(dsn)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
}

// StoreVideoChannel stores the association between a video title and a channel_id in the database
func StoreVideoChannel(videoTitle, channelID string) error {
	videoChannel := models.VideoChannel{
		VideoTitle: videoTitle,
		ChannelID:  channelID,
	}

	result := db.Save(&videoChannel)
	if result.Error != nil {
		return result.Error
	}
	return nil
}

// GetChannelIDByVideoTitle retrieves the channel_id associated with a video title from the database
func GetChannelIDByVideoTitle(videoTitle string) (string, error) {
	var videoChannel models.VideoChannel
	result := db.First(&videoChannel, "video_title = ?", videoTitle)
	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			return "", nil
		}
		return "", result.Error
	}
	return videoChannel.ChannelID, nil
}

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
	TopicChannelMap   map[string]string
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
	token := strings.TrimSpace(secrets.GetSecret("discord-bot-token", "DISCORD_BOT_TOKEN", ""))
	guildID := strings.TrimSpace(secrets.GetSecret("discord-guild-id", "DISCORD_GUILD_ID", ""))

	TopicChannelMap["sports"] = strings.TrimSpace(secrets.GetSecret("discord-sports-channel-id", "DISCORD_SPORTS_CHANNEL_ID", ""))
	TopicChannelMap["art"] = strings.TrimSpace(secrets.GetSecret("discord-art-channel-id", "DISCORD_ART_CHANNEL_ID", ""))
	TopicChannelMap["gaming"] = strings.TrimSpace(secrets.GetSecret("discord-gaming-channel-id", "DISCORD_GAMING_CHANNEL_ID", ""))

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
	if channelID == "" {
		return
	}

	activeFetchersMu.Lock()
	if activeFetchers[channelID] {
		activeFetchersMu.Unlock()
		log.Printf("Fetcher already running for channel %s, skipping start", channelID)
		return
	}
	activeFetchers[channelID] = true
	activeFetchersMu.Unlock()

	// start initially + ticker
	d.fetchAndStore(channelID, limit)
	ticker := time.NewTicker(interval)
	go func() {
		for range ticker.C {
			d.fetchAndStore(channelID, limit)
		}
	}()
	log.Printf("Started message fetcher for channel %s", channelID)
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
func GetAllVideoChannels() ([]models.VideoChannel, error) {
	var videoChannels []models.VideoChannel
	err := db.Find(&videoChannels).Error
	return videoChannels, err
}
