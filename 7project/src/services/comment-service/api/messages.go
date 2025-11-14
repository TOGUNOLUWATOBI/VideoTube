// api/api.go
package api

import (
	"comment-service/services"
	"encoding/json"
	"net/http"
)

// MessagesByTopicHandler returns JSON list of messages for a specific topic
func MessagesByTopicHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	topic := r.URL.Query().Get("topic")
	if topic == "" {
		http.Error(w, "topic parameter is required", http.StatusBadRequest)
		return
	}
	msgs := services.GetMessagesByTopic(topic)
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(msgs)
}

// MessagesByChannelHandler returns JSON list of messages for a specific channel
func MessagesByChannelHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	channelID := r.URL.Query().Get("channel_id")
	if channelID == "" {
		http.Error(w, "channel_id parameter is required", http.StatusBadRequest)
		return
	}
	msgs := services.GetMessagesByChannel(channelID)
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(msgs)
}

// HealthHandler checks service status
func HealthHandler(d *services.DiscordService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if d == nil || d.Session == nil {
			http.Error(w, "discord not initialized", http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	}
}

type sendMessageRequest struct {
	ChannelID string `json:"channel_id"`
	Content   string `json:"content"`
	Author    string `json:"author"`
}

func SendMessageHandler(d *services.DiscordService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		if d == nil || d.Session == nil {
			http.Error(w, "discord not initialized", http.StatusServiceUnavailable)
			return
		}
		var req sendMessageRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid body", http.StatusBadRequest)
			return
		}
		if req.ChannelID == "" || req.Content == "" {
			http.Error(w, "channel_id and content are required", http.StatusBadRequest)
			return
		}

		// Format message: prefix with author so that it appears who wrote it.
		// This is the simple approach. For messages appearing as the actual user,
		// see the webhook option in the notes below.
		formatted := req.Content
		if req.Author != "" {
			formatted = "**" + req.Author + ":** " + req.Content
		}

		_, err := d.Session.ChannelMessageSend(req.ChannelID, formatted)
		if err != nil {
			http.Error(w, "failed to send message: "+err.Error(), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"ok":true}`))
	}
}
