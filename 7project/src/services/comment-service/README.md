# Comment Service
# Discord Bot Setup Guide

This guide explains **only** how to create a Discord bot, generate the required tokens and IDs, create the server/channels, and fill your `.env` file.  

⚠️ **Never share your bot token publicly. If a token has been exposed, reset it immediately in the Discord Developer Portal.**

---

## 1. Enable Developer Mode (Required)
To copy IDs later:

1. Open Discord  
2. Go to **User Settings → Advanced**  
3. Enable **Developer Mode**

---

## 2. Create Your Discord Server
1. In Discord, click the **+** icon → **Create My Own**  
2. Name your server (e.g., `Videotube`)  
3. Create the following **text channels**:
   - `sports`
   - `art`
   - `gaming`

You may use any names you want, as long as you correctly copy their IDs later.

---

## 3. Get the Server & Channel IDs
With Developer Mode enabled:

- **Server (Guild) ID**  
  Right-click the server icon → **Copy Server ID**

- **Channel IDs**  
  Right-click each channel (sports / art / gaming) → **Copy Channel ID**

This will give you values like:
1430203860458147933
1433091019234213998


---

## 4. Create a Discord Bot (Developer Portal)
1. Go to: https://discord.com/developers/applications  
2. Click **New Application**  
3. Give it a name → click **Create**  
4. Go to the **Bot** tab → click **Add Bot**  
5. (Optional) Rename your bot  
6. **Copy your Bot Token**  
   - Click **Reset Token** if you need to regenerate it  
   - Store it safely — you will need it in your `.env`

⚠️ **Do NOT hardcode or commit the token into Git.**

---

## 5. Invite the Bot to Your Server (Permissions)
Your bot needs permission to **read**, **send messages**, and optionally **create channels**.

1. In the Developer Portal, go to:  
   **OAuth2 → URL Generator**
2. Under **Scopes**, check:
   - `bot`
3. Under **Bot Permissions**, check:
   - `View Channels`
   - `Send Messages`
   - `Read Message History`
   - `Manage Channels` (only if your bot needs to create channels)

A URL will be generated.  
Open it in a browser → choose your server → authorize the bot.

---

## 6. Fill Your `.env` File
Create a `.env` at the root of your Go service and fill in the values:

```env
DISCORD_BOT_TOKEN=YOUR_BOT_TOKEN_HERE

DISCORD_GUILD_ID=YOUR_SERVER_ID

DISCORD_SPORTS_CHANNEL_ID=YOUR_SPORTS_CHANNEL_ID
DISCORD_ART_CHANNEL_ID=YOUR_ART_CHANNEL_ID
DISCORD_GAMING_CHANNEL_ID=YOUR_GAMING_CHANNEL_ID
