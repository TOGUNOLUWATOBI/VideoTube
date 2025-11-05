// api/api.go
package api

import (
	"comment-service/services"
	"encoding/json"
	"log"
	"net/http"
	"time"
)

// CreateChannelHandler creates a channel using the DiscordService
// CreateChannelHandler creates a channel using the DiscordService
func CreateChannelHandler(d *services.DiscordService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		title := r.URL.Query().Get("title")
		if title == "" {
			http.Error(w, "missing title", http.StatusBadRequest)
			return
		}
		id, err := d.CreateChannelForVideo(title)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		// Store channel id and title
		err = services.StoreVideoChannel(title, id)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		// --- START:  ---

		log.Printf("Starting message fetcher for newly created channel %s (title=%s)", id, title)
		d.StartMessageFetcher(id, 5*time.Second, 10)
		// --- END ---

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"channel_id": id})
	}
}

// GetChannelByVideoTitleHandler returns the channel_id associated with a video title
func GetChannelByVideoTitleHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	title := r.URL.Query().Get("title")
	if title == "" {
		http.Error(w, "missing title", http.StatusBadRequest)
		return
	}
	channelID, err := services.GetChannelIDByVideoTitle(title)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if channelID == "" {
		http.Error(w, "channel not found", http.StatusNotFound)
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]string{"channel_id": channelID})
}
