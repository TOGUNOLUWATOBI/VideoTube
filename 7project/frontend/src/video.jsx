import React, { useState, useEffect } from "react";
import ReactPlayer from "react-player";
import { useNavigate } from "react-router-dom";
import { authUtils } from "./utils/auth";
import "./style.css";

export default function VideoPlayerPage() {
  const navigate = useNavigate();
  const [videos, setVideos] = useState([]);
  const [selectedVideo, setSelectedVideo] = useState(null);
  const [videoUrls, setVideoUrls] = useState(null);
  const [selectedQuality, setSelectedQuality] = useState("hd_720");
  const [isLoading, setIsLoading] = useState(true);
  const [error, setError] = useState(null);

  // get videos from backend
  useEffect(() => {
    const fetchVideos = async () => {
      try {
        // Check if user is authenticated
        if (!authUtils.isAuthenticated()) {
          navigate('/Auth');
          return;
        }

        const response = await authUtils.authenticatedFetch(
          "http://localhost:8082/api/v1/upload/videos",
          { method: "GET" }
        );

        if (!response.ok) {
          if (response.status === 401) {
            authUtils.removeToken();
            navigate('/Auth');
            return;
          }
          throw new Error("failed to get videos");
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

    if (video.status !== "ready") {
      setError(`Video is ${video.status}. Please wait for transcoding to complete.`);
      return;
    }

    try {
      const response = await authUtils.authenticatedFetch(
        `http://localhost:8082/api/v1/upload/video/${video.id}/stream-urls`,
        { method: "GET" }
      );

      if (!response.ok) {
        throw new Error("Failed to get video URLs");
      }

      const data = await response.json();
      setVideoUrls(data.urls);
      setError(null);
    } catch (err) {
      setError(err.message);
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
            {selectedVideo && videoUrls && (
              <div className="video-player">
                <h3>{selectedVideo.title}</h3>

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
                  <ReactPlayer
                    url={videoUrls[selectedQuality]}
                    controls={true}
                    width="100%"
                    height="auto"
                    playing={false}
                    config={{
                      file: {
                        attributes: {
                          controlsList: 'nodownload'
                        }
                      }
                    }}
                  />
                </div>
              </div>
            )}

            {selectedVideo && !videoUrls && selectedVideo.status !== "ready" && (
              <div className="video-player">
                <h3>{selectedVideo.title}</h3>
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
          </div>
        )}
      </div>
    </div>
  );
}
