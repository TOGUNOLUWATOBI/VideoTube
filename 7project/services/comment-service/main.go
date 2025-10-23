package main

import (
	"comment-service/services"
	"encoding/json"
	"fmt"
	"html/template"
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

	channelID := os.Getenv("DISCORD_CHANNEL_ID")
	if channelID == "" {
		log.Fatal("DISCORD_CHANNEL_ID missing")
	}

	discordService, err := services.NewDiscordService()
	if err != nil {
		log.Fatal(err)
	}
	defer discordService.Session.Close()

	discordService.StartMessageFetcher(channelID, 5*time.Second, 10)

	http.HandleFunc("/latest", func(w http.ResponseWriter, r *http.Request) {
		msgs := services.GetLatestMessages()
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(msgs)
	})

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		tpl := `
<!doctype html>
<html>
<head>
  <meta charset="utf-8"/>
  <title>Discord - Derniers messages</title>
  <style>
    body { font-family: Arial; margin: 20px; }
    .msg { border-bottom: 1px solid #eee; padding: 8px; }
    .author { font-weight: bold; }
    .time { color: #888; font-size: 0.9em; margin-left: 8px; }
    .open-btn { display:inline-block; padding:8px 12px; background:#5865F2; color:white; border-radius:6px; text-decoration:none; margin-bottom:12px;}
  </style>
</head>
<body>
  <a class="open-btn" href="https://discord.com/channels/{{.GuildID}}/{{.ChannelID}}" target="_blank" rel="noopener">Ouvrir Discord</a>
  <div id="messages">
    {{range .Messages}}
      <div class="msg">
        <span class="author">{{.Author}}</span>
        <span class="time">{{.Timestamp}}</span>
        <div class="content">{{.Content}}</div>
      </div>
    {{else}}
      <div>Aucun message</div>
    {{end}}
  </div>
<script>
  async function refresh(){
    try {
      const res = await fetch('/latest');
      const msgs = await res.json();
      const container = document.getElementById('messages');
      container.innerHTML = '';
      for(const m of msgs){
        const d = document.createElement('div');
        d.className = 'msg';
        d.innerHTML = '<span class="author">'+escapeHtml(m.author)+'</span> <span class="time">'+escapeHtml(m.timestamp)+'</span><div class="content">'+escapeHtml(m.content)+'</div>';
        container.appendChild(d);
      }
    } catch(e){ console.error(e); }
  }
  function escapeHtml(s){ if(!s) return ''; return s.replace(/[&<>"']/g, c=>({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c])); }
  setInterval(refresh, 5000); 
  refresh();
</script>
</body>
</html>
`
		data := struct {
			GuildID   string
			ChannelID string
			Messages  []services.MessagePayload
		}{
			GuildID:   discordService.GuildID,
			ChannelID: channelID,
			Messages:  services.GetLatestMessages(),
		}
		t := template.Must(template.New("index").Parse(tpl))
		_ = t.Execute(w, data)
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "18080"
	}
	fmt.Println("Server listening on :" + port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
