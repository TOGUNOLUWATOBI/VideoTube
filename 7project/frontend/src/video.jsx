import React, { useState, useEffect, useCallback } from "react";
import { useNavigate, useLocation } from "react-router-dom";
import { authUtils } from "./utils/auth";
import { API_ENDPOINTS } from "./config/api";
import "./style.css";

export default function VideoPlayerPage() {
  const navigate = useNavigate();
  const location = useLocation();
  const [videos, setVideos] = useState([]);
  const [selectedVideo, setSelectedVideo] = useState(null);
  const [videoUrls, setVideoUrls] = useState(null);
  const [selectedQuality, setSelectedQuality] = useState("hd_720");
  const [isLoading, setIsLoading] = useState(true);
  const [error, setError] = useState(null);

  // Discord / comment state
  const [discordMessages, setDiscordMessages] = useState([]);
  const [discordLoading, setDiscordLoading] = useState(false);
  const [discordError, setDiscordError] = useState(null);
  const [discordChannelId, setDiscordChannelId] = useState(null);

  const [newMessage, setNewMessage] = useState("");
  const [sendingMessage, setSendingMessage] = useState(false);
  const [sendError, setSendError] = useState(null);

  // Helper function to get current user's ID
  const getCurrentUserId = () => {
    const user = authUtils.getUser();
    console.log('Current user object:', user); // Debug log
    // Check various possible field names
    return user?.id || user?.user_id || user?.ID || null;
  };

  // Helper functions to filter videos
  const getMyVideos = () => {
    const userId = getCurrentUserId();
    console.log('My user ID:', userId); // Debug log
    console.log('All videos:', videos); // Debug log
    if (!userId) return [];
    const myVids = videos.filter(v => {
      console.log(`Video ${v.title} (${v.id}) user_id: "${v.user_id}", my userId: "${userId}", match: ${v.user_id === userId}`); // Debug log
      return v.user_id === userId;
    });
    console.log('My videos count:', myVids.length); // Debug log
    return myVids;
  };

  const getOtherPublicVideos = () => {
    const userId = getCurrentUserId();
    console.log('Filtering other public videos, my userId:', userId); // Debug log
    if (!userId) {
      console.log('No user ID, showing all public videos'); // Debug log
      const publicVids = videos.filter(v => v.is_public);
      console.log('All public videos count:', publicVids.length); // Debug log
      return publicVids;
    }
    const otherVids = videos.filter(v => {
      const isPublic = v.is_public;
      const isNotMine = v.user_id !== userId;
      console.log(`Video ${v.title}: is_public=${isPublic}, user_id="${v.user_id}" !== "${userId}" = ${isNotMine}`); // Debug log
      return isPublic && isNotMine;
    });
    console.log('Other public videos count:', otherVids.length); // Debug log
    return otherVids;
  };

  // Fetch videos from backend
  useEffect(() => {
    const fetchVideos = async () => {
      try {
        const isAuthenticated = authUtils.isAuthenticated();
        let response;

        if (isAuthenticated) {
          // Fetch all videos user has access to (private + public)
          response = await authUtils.authenticatedFetch(
            API_ENDPOINTS.UPLOAD.VIDEOS,
            { method: "GET" }
          );
          if (!response.ok) {
            if (response.status === 401) {
              authUtils.removeToken();
              response = await fetch(API_ENDPOINTS.UPLOAD.PUBLIC_VIDEOS);
            } else {
              throw new Error("Failed to get videos");
            }
          }
        } else {
          // Unauthenticated users: only public videos
          response = await fetch(API_ENDPOINTS.UPLOAD.PUBLIC_VIDEOS);
          if (!response.ok) throw new Error("Failed to get public videos");
        }

        const data = await response.json();
        setVideos(data.videos || []);

        // Auto-select video from URL if present
        const params = new URLSearchParams(location.search);
        const videoId = params.get("id");
        if (videoId && data.videos) {
          const video = data.videos.find(v => v.id === videoId);
          if (video) {
            console.log('Auto-selecting video from URL:', video);
            // Directly call the selection logic here instead of using handleVideoSelect
            setSelectedVideo(video);
            if (video.status === "ready") {
              loadVideoUrls(video);
            }
          }
        }
      } catch (err) {
        setError(err.message);
      } finally {
        setIsLoading(false);
      }
    };
    fetchVideos();
  }, [location.search]);

  // Function to load video URLs
  const loadVideoUrls = async (video) => {
    setVideoUrls(null);
    setError(null);

    if (video.status !== "ready") {
      setError(`Video is ${video.status}. Please wait for transcoding to complete.`);
      return;
    }

    try {
      const isAuthenticated = authUtils.isAuthenticated();
      let response;

      if (isAuthenticated) {
        response = await authUtils.authenticatedFetch(
          API_ENDPOINTS.UPLOAD.STREAM_URLS(video.id),
          { method: "GET" }
        );
      } else {
        response = await fetch(API_ENDPOINTS.UPLOAD.STREAM_URLS(video.id));
      }

      if (!response.ok) {
        if (response.status === 403) throw new Error("This is a private video. Please log in to view it.");
        throw new Error("Failed to get video URLs");
      }

      const data = await response.json();
      setVideoUrls(data.urls);
      setError(null);

      // Only fetch Discord messages if video is public
      if (video.is_public) {
        fetchDiscordChannel(video.title);
      }
    } catch (err) {
      setError(err.message);
    }
  };

  // Fetch video URLs when a video is selected
  const handleVideoSelect = async (video) => {
    setSelectedVideo(video);
    setVideoUrls(null);
    setError(null);
    setDiscordMessages([]);
    setDiscordError(null);
    setDiscordChannelId(null);
    setNewMessage("");
    setSendError(null);

    loadVideoUrls(video);
  };

  // Fetch Discord messages for a given video
  const fetchDiscordChannel = useCallback(async (videoTitle) => {
    try {
      setDiscordLoading(true);
      setDiscordError(null);

      // Get channel ID by video title
      const channelResponse = await fetch(API_ENDPOINTS.COMMENT.CHANNEL_BY_TITLE(videoTitle));
      if (!channelResponse.ok) throw new Error("Failed to get Discord channel ID");

      const channelData = await channelResponse.json();
      const channel_id = channelData?.channel_id;

      if (!channel_id) {
        setDiscordMessages([]);
        setDiscordError("No channel associated with this video.");
        setDiscordChannelId(null);
        return;
      }

      setDiscordChannelId(channel_id);

      // Get messages only for public videos
      const messagesResponse = await fetch(API_ENDPOINTS.COMMENT.MESSAGES_BY_CHANNEL(channel_id));
      if (!messagesResponse.ok) throw new Error("Failed to get Discord messages");

      const messagesData = await messagesResponse.json();
      const messages = Array.isArray(messagesData)
        ? messagesData
        : (Array.isArray(messagesData?.messages) ? messagesData.messages : []);

      setDiscordMessages(messages);
    } catch (err) {
      setDiscordError(err.message || "Unknown error");
      setDiscordMessages([]);
      setDiscordChannelId(null);
    } finally {
      setDiscordLoading(false);
    }
  }, []);

  // Poll messages while a public video is selected
  useEffect(() => {
    if (!selectedVideo || !selectedVideo.is_public) return;

    fetchDiscordChannel(selectedVideo.title);
    const intervalId = setInterval(() => {
      fetchDiscordChannel(selectedVideo.title);
    }, 50000);

    return () => clearInterval(intervalId);
  }, [selectedVideo, fetchDiscordChannel]);

  const safeMessages = Array.isArray(discordMessages) ? discordMessages : [];

  // Send message to Discord (only for public videos)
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

    if (!selectedVideo.is_public) {
      setSendError("Cannot send messages for private videos.");
      return;
    }

    const user = authUtils.getUser ? authUtils.getUser() : null;
    const username = user?.username || user?.name || "Anonymous";

    const payload = {
      channel_id: discordChannelId,
      content: newMessage.trim(),
      author: username,
    };

    setSendingMessage(true);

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
      const response = await authUtils.authenticatedFetch(
        API_ENDPOINTS.COMMENT.SEND_MESSAGE,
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

      await fetchDiscordChannel(selectedVideo.title);
    } catch (err) {
      setSendError(err.message || "Failed to send message");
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
        {isLoading ? (
          <p className="loading">Loading videos...</p>
        ) : error ? (
          <p className="error-message">{error}</p>
        ) : videos.length === 0 ? (
          <div className="empty-state">
            <div className="empty-state-icon">🎬</div>
            <h3>No videos yet</h3>
            <p>{authUtils.isAuthenticated() ? 'Start by uploading your first video' : 'No public videos available yet'}</p>
            {authUtils.isAuthenticated() && (
              <button onClick={() => navigate('/Upload')} className="hero-btn">
                Upload Your First Video
              </button>
            )}
          </div>
        ) : (
          <div className="video-container">
            {/* Left Sidebar - Scrollable Video Lists */}
            <div className="video-sidebar">
              {/* Your Videos Section - Shows all user's videos (public and private) */}
              {authUtils.isAuthenticated() && getMyVideos().length > 0 && (
                <div className="video-section">
                  <h2>Your Videos 📹</h2>
                  <div className="video-list">
                    {getMyVideos().map((video) => (
                      <div
                        key={video.id}
                        className={`video-item ${selectedVideo?.id === video.id ? "selected" : ""}`}
                        onClick={() => handleVideoSelect(video)}
                      >
                        <div>
                          <strong>{video.title}</strong>
                          {!video.is_public && <span style={{ marginLeft: '8px', fontSize: '0.9em' }}>🔒</span>}
                          {video.is_public && <span style={{ marginLeft: '8px', fontSize: '0.9em' }}>🌐</span>}
                        </div>
                        <span className={`video-status ${video.status}`}>
                          {video.status === 'ready' ? '✓ Ready' :
                           video.status === 'processing' ? '⏳ Processing' :
                           video.status === 'queued' ? '⏸ Queued' :
                           video.status}
                        </span>
                      </div>
                    ))}
                  </div>
                </div>
              )}

              {/* Public Videos Section - Shows other users' public videos */}
              {getOtherPublicVideos().length > 0 && (
                <div className="video-section">
                  <h2>Public Videos 🌐</h2>
                  <div className="video-list">
                    {getOtherPublicVideos().map((video) => (
                      <div
                        key={video.id}
                        className={`video-item ${selectedVideo?.id === video.id ? "selected" : ""}`}
                        onClick={() => handleVideoSelect(video)}
                      >
                        <div>
                          <strong>{video.title}</strong>
                        </div>
                        <span className={`video-status ${video.status}`}>
                          {video.status === 'ready' ? '✓ Ready' :
                           video.status === 'processing' ? '⏳ Processing' :
                           video.status === 'queued' ? '⏸ Queued' :
                           video.status}
                        </span>
                      </div>
                    ))}
                  </div>
                </div>
              )}
            </div>

            {/* Right Side - Video Player */}
            <div className="video-player-container">
              {selectedVideo ? (
                <div className="video-player">
                  <h3>{selectedVideo.title}</h3>

                  {videoUrls ? (
                    <>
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
                    <p>{selectedVideo.status === 'transcoding'
                      ? '🎬 Your video is being transcoded. Please check back soon!'
                      : selectedVideo.status === 'pending'
                      ? '⏳ Video is queued for transcoding.'
                      : `Video is ${selectedVideo.status}. Please wait.`}</p>
                  )}

                  {/* Message composer and Discord messages */}
                  {selectedVideo.is_public && (
                    <>
                    <div style={{ marginBottom: 20, marginTop:20 }}>
                      <a
                        href={`https://discord.com/channels/1430203860458147933/${discordChannelId}`}
                        target="_blank"
                        rel="noopener noreferrer"
                        className="btn btn-primary"
                      >
                        Open Discord Channel
                      </a>
                      </div>
                      <div className="message-composer">
                        <div className="composer-header">
                          <div className="composer-title">Send a message</div>
                          <div className="sending-indicator">
                            {sendingMessage ? "Sending..." : discordChannelId ? "Connected" : "No channel"}
                          </div>
                        </div>

                        <form onSubmit={handleSendMessage} style={{ display: "flex", flexDirection: "column", gap: 8 }}>
                          <textarea
                            className="composer-textarea"
                            value={newMessage}
                            onChange={(e) => setNewMessage(e.target.value)}
                            placeholder={discordChannelId ? "Write a message..." : "No Discord channel."}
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
                    </>
                  )}
                </div>
              ) : (
                <div className="no-video-selected">
                  <div className="empty-state-icon">🎬</div>
                  <h3>Select a video to watch</h3>
                  <p>Choose from your videos or public videos on the left</p>
                </div>
              )}
            </div>
          </div>
        )}
      </div>
    </div>
  );
}
