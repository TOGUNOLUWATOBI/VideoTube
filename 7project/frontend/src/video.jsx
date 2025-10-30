import React, { useState, useEffect } from "react";
import { useNavigate } from "react-router-dom";
import { authUtils } from "./utils/auth";
import { API_ENDPOINTS } from "./config/api";
import "./style.css";

export default function VideoPlayerPage() {
  const navigate = useNavigate();
  const [videos, setVideos] = useState([]);
  const [selectedVideo, setSelectedVideo] = useState(null);
  const [videoUrls, setVideoUrls] = useState(null);
  const [selectedQuality, setSelectedQuality] = useState("hd_720");
  const [isLoading, setIsLoading] = useState(true);
  const [error, setError] = useState(null);

  const [discordMessages, setDiscordMessages] = useState([]);
  const [discordLoading, setDiscordLoading] = useState(false);
  const [discordError, setDiscordError] = useState(null);
  const [discordChannelId, setDiscordChannelId] = useState(null);

  // message box state
  const [newMessage, setNewMessage] = useState("");
  const [sendingMessage, setSendingMessage] = useState(false);
  const [sendError, setSendError] = useState(null);

  // Fetch videos from backend
  useEffect(() => {
    const fetchVideos = async () => {
      try {
        if (!authUtils.isAuthenticated()) {
          navigate('/Auth');
          return;
        }
        const response = await authUtils.authenticatedFetch(
          API_ENDPOINTS.UPLOAD.VIDEOS,
          { method: "GET" }
        );
        if (!response.ok) {
          if (response.status === 401) {
            authUtils.removeToken();
            navigate('/Auth');
            return;
          }
          throw new Error("Failed to get videos");
        }
        const data = await response.json();
        setVideos(data.videos || []);
      } catch (err) {
        setError(err.message);
      } finally {
        setIsLoading(false);
      }
    };
    fetchVideos();
  }, [navigate]);

  // Fetch video stream URLs when a video is selected
  const handleVideoSelect = async (video) => {
    setSelectedVideo(video);
    setVideoUrls(null);
    setError(null);
    setDiscordMessages([]);
    setDiscordError(null);
    setDiscordChannelId(null);
    setNewMessage("");
    setSendError(null);

    if (video.status !== "ready") {
      setError(`Video is ${video.status}. Please wait for transcoding to complete.`);
      return;
    }

    try {
      const response = await authUtils.authenticatedFetch(
        API_ENDPOINTS.UPLOAD.STREAM_URLS(video.id),
        { method: "GET" }
      );
      if (!response.ok) {
        throw new Error("Failed to get video URLs");
      }
      const data = await response.json();
      setVideoUrls(data.urls);
      setError(null);

      // Fetch Discord channel ID and messages once immediately (polling useEffect will handle repeats)
      await fetchDiscordChannel(video.title);
    } catch (err) {
      setError(err.message);
    }
  };

  // Fetch Discord channel ID and messages
  const fetchDiscordChannel = async (videoTitle) => {
    try {
      setDiscordLoading(true);
      setDiscordError(null);

      // Get channel_id by video title
      const channelResponse = await fetch(`http://localhost:18080/channel-by-title?title=${encodeURIComponent(videoTitle)}`);
      if (!channelResponse.ok) {
        throw new Error("Failed to get Discord channel ID");
      }
      const channelData = await channelResponse.json();
      const channel_id = channelData?.channel_id;
      if (!channel_id) {
        setDiscordMessages([]);
        setDiscordError("No channel associated with this video.");
        setDiscordChannelId(null);
        return;
      }

      setDiscordChannelId(channel_id);

      // Get messages by channel_id
      const messagesResponse = await fetch(`http://localhost:18080/messages?channel_id=${channel_id}`);
      if (!messagesResponse.ok) {
        throw new Error("Failed to get Discord messages");
      }
      const messagesData = await messagesResponse.json();

      const messages = Array.isArray(messagesData)
        ? messagesData
        : (Array.isArray(messagesData?.messages) ? messagesData.messages : []);
      console.log("Fetched discord messages:", messages);
      setDiscordMessages(messages);
    } catch (err) {
      setDiscordError(err.message || "Unknown error");
      console.error("Error fetching Discord messages:", err);
      setDiscordMessages([]); // fallback 
      setDiscordChannelId(null);
    } finally {
      setDiscordLoading(false);
    }
  };

  // Poll while a video is selected
  useEffect(() => {
    if (!selectedVideo) return;

    console.log('Start polling discord messages for', selectedVideo.title);

    // fetch immediately then poll
    fetchDiscordChannel(selectedVideo.title);
    const intervalId = setInterval(() => {
      fetchDiscordChannel(selectedVideo.title);
    }, 50000);

    return () => {
      clearInterval(intervalId);
      console.log('Stopped polling for', selectedVideo.title);
    };
  }, [selectedVideo]);

  const safeMessages = Array.isArray(discordMessages) ? discordMessages : [];

  // Send message to backend -> Discord (bot posts message prefixed by username)
  const handleSendMessage = async (e) => {
    e.preventDefault();
    setSendError(null);

    if (!newMessage.trim()) {
      setSendError("Message cannot be empty");
      return;
    }
    if (!discordChannelId) {
      setSendError("No Discord channel associated with this video.");
      return;
    }
    if (!authUtils.isAuthenticated()) {
      setSendError("You must be logged in to send messages.");
      return;
    }

    // Get user display name from authUtils if available, otherwise use fallback
    const user = authUtils.getUser ? authUtils.getUser() : null;
    const username = user?.username || user?.name || "Anonymous";

    const payload = {
      channel_id: discordChannelId,
      content: newMessage.trim(),
      author: username,
      // optional: video_title: selectedVideo?.title
    };

    setSendingMessage(true);

    // optimistic update: append to messages so UI feels snappy
    const optimistic = {
      id: `optim-${Date.now()}`,
      author: username,
      content: newMessage.trim(),
      timestamp: new Date().toISOString(),
      channel_id: discordChannelId,
    };
    setDiscordMessages((prev) => [...prev, optimistic]);
    setNewMessage("");

    try {
      // Use your authenticated fetch helper so token is sent
      const response = await authUtils.authenticatedFetch(
        `http://localhost:18080/send-message`,
        {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify(payload),
        }
      );

      if (!response.ok) {
        const errData = await response.json().catch(() => null);
        throw new Error(errData?.message || "Failed to send message");
      }

      // Refresh messages from server to get canonical list
      await fetchDiscordChannel(selectedVideo.title);
    } catch (err) {
      console.error("Send message error:", err);
      setSendError(err.message || "Failed to send message");
      // rollback optimistic update: remove the optimistic message
      setDiscordMessages((prev) => prev.filter(m => !m.id?.startsWith?.("optim-")));
    } finally {
      setSendingMessage(false);
    }
  };

  return (
    <div className="video-player-page">
      <div className="navigation">
        <div className="nav-container">
          <div className="text-wrapper">VIDEOTUBE</div>
          <div className="items">
            <button onClick={() => navigate('/')} className="button">
              <div className="text-wrapper">Home</div>
            </button>
            <button onClick={() => navigate('/Upload')} className="button">
              <div className="text-wrapper">Upload</div>
            </button>
          </div>
        </div>
      </div>
      <div className="content">
        <h2>Your Videos</h2>
        {isLoading ? (
          <p className="loading">Loading your videos</p>
        ) : error ? (
          <p className="error-message">{error}</p>
        ) : videos.length === 0 ? (
          <div className="empty-state">
            <div className="empty-state-icon">🎬</div>
            <h3>No videos yet</h3>
            <p>Start by uploading your first video</p>
            <button onClick={() => navigate('/Upload')} className="hero-btn">
              Upload Your First Video
            </button>
          </div>
        ) : (
          <div className="video-container">
            {/* Video list */}
            <div className="video-list">
              {videos.map((video) => (
                <div
                  key={video.id}
                  className={`video-item ${selectedVideo?.id === video.id ? "selected" : ""}`}
                  onClick={() => handleVideoSelect(video)}
                >
                  <strong>{video.title}</strong>
                  <span className={`video-status ${video.status}`}>
                    {video.status === 'ready' ? '✓ Ready' :
                     video.status === 'transcoding' ? '⏳ Transcoding' :
                     '⏸ Pending'}
                  </span>
                </div>
              ))}
            </div>
            {/* Video player */}
            {selectedVideo && (
              <div className="video-player">
                <h3>{selectedVideo.title}</h3>

                {/* Video player */}
                {videoUrls ? (
                  <>
                    {/* Quality selector */}
                    <div className="quality-selector">
                      <label>Quality:</label>
                      <select
                        value={selectedQuality}
                        onChange={(e) => setSelectedQuality(e.target.value)}
                      >
                        {videoUrls.hd_1080 && <option value="hd_1080">1080p Full HD</option>}
                        {videoUrls.hd_720 && <option value="hd_720">720p HD</option>}
                        {videoUrls.sd_480 && <option value="sd_480">480p SD</option>}
                        {videoUrls.sd_360 && <option value="sd_360">360p</option>}
                      </select>
                    </div>
                    <div className="video-player-wrapper">
                      <video
                        key={videoUrls[selectedQuality]}
                        controls
                        controlsList="nodownload"
                        style={{ width: '100%', maxHeight: '600px' }}
                        onError={(e) => {
                          console.error('Video playback error:', e);
                          setError('Failed to load video. The signed URL might have expired.');
                        }}
                      >
                        <source src={videoUrls[selectedQuality]} type="video/mp4" />
                        Your browser does not support the video tag.
                      </video>
                    </div>
                  </>
                ) : (
                  <div>
                    <p>
                      {selectedVideo.status === 'transcoding'
                        ? '🎬 Your video is being transcoded into multiple qualities. This usually takes 1-3 minutes. Please check back soon!'
                        : selectedVideo.status === 'pending'
                        ? '⏳ Video is queued for transcoding. Processing will start shortly.'
                        : `Video is ${selectedVideo.status}. Please wait for transcoding to complete.`
                      }
                    </p>
                  </div>
                )}

                {/* --- Message composer box (nice card) --- */}
<div className="message-composer">
  <div className="composer-header">
    <div>
      <div className="composer-title">Send a message</div>
    </div>
    <div className="sending-indicator">
      {sendingMessage ? "Sending..." : discordChannelId ? "Connected" : "No channel"}
    </div>
  </div>

  <form onSubmit={handleSendMessage} style={{ display: "flex", flexDirection: "column", gap: 8 }}>
    <textarea
      className="composer-textarea"
      value={newMessage}
      onChange={(e) => setNewMessage(e.target.value)}
      placeholder={discordChannelId ? "Write a message for the associated Discord channel..." : "No Discord channel associated with this video."}
      rows={3}
      disabled={!discordChannelId || sendingMessage}
    />

    <div className="composer-actions">
      <div className="composer-helpers">
        <span style={{color: 'var(--text-light)'}}>{sendError ? sendError : ""}</span>
      </div>

      <div style={{ display: 'flex', gap: 8 }}>
        <button
          type="button"
          onClick={() => setNewMessage("")}
          disabled={sendingMessage}
          className="btn btn-secondary"
          aria-label="Cancel message"
        >
          Cancel
        </button>
        <button
          type="submit"
          disabled={!discordChannelId || sendingMessage || !newMessage.trim()}
          className="btn btn-primary"
          aria-label="Send to Discord"
        >
          {sendingMessage ? "Sending..." : "Send to Discord"}
        </button>
      </div>
    </div>
  </form>
</div>


                {/* Discord messages section */}
                <div className="discord-messages">
                  <h4>Discord Discussion</h4>
                  {discordLoading ? (
                    <p>Loading messages...</p>
                  ) : discordError ? (
                    <p className="error-message">{discordError}</p>
                  ) : safeMessages.length === 0 ? (
                    <p>No messages yet. Be the first to comment!</p>
                  ) : (
                    <div className="message-grid">
                      {safeMessages.map((msg, index) => (
                        <div key={msg.id || index} className="message-card">
                          <div className="message-header">
                            <span className="message-author">{msg.author}</span>
                            <span className="message-date">
                              {new Date(msg.timestamp).toLocaleString()}
                            </span>
                          </div>
                          <p className="message-content">{msg.content}</p>
                        </div>
                      ))}
                    </div>
                  )}
                </div>
              </div>
            )}
          </div>
        )}
      </div>
    </div>
  );
}
