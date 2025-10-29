package api

import (
	"encoding/json"
	"net/http"

	"comment-service/services"
)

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
		_ = json.NewEncoder(w).Encode(map[string]string{"channel_id": id})
	}
}
