import React, { useState, useEffect } from "react";
import ReactPlayer from "react-player";
import { useNavigate } from "react-router-dom";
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
        const token = localStorage.getItem("token");

        if (!token) {
          navigate('/Auth');
          return;
        }

        const response = await fetch("http://localhost:8082/api/v1/upload/videos", {
          method: "GET",
          headers: {
            "Content-Type": "application/json",
            Authorization: `Bearer ${token}`,
          },
        });

        if (!response.ok) {
          if (response.status === 401) {
            localStorage.removeItem("token");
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
      const token = localStorage.getItem("token");
      const response = await fetch(`http://localhost:8082/api/v1/upload/video/${video.id}/stream-urls`, {
        method: "GET",
        headers: {
          "Content-Type": "application/json",
          Authorization: `Bearer ${token}`,
        },
      });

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
        <div className="text-wrapper">VIDEOTUBE</div>
      </div>

      <div className="content">
        <h2>Video</h2>

        {isLoading ? (
          <p>Loading...</p>
        ) : error ? (
          <p className="error-message">{error}</p>
        ) : videos.length === 0 ? (
          <p>No video available.</p>
        ) : (
          <div className="video-container">
            {/*list of videos*/} 
            <div className="video-list">
              {videos.map((video) => (
                <div
                  key={video.id}
                  className={`video-item ${selectedVideo?.id === video.id ? "selected" : ""}`}
                  onClick={() => handleVideoSelect(video)}
                >
                  <p><strong>{video.title}</strong></p>
                  <p style={{ fontSize: "12px", color: "#666" }}>
                    Status: {video.status}
                  </p>
                </div>
              ))}
            </div>

            {/* Video player */}
            {selectedVideo && videoUrls && (
              <div className="video-player">
                <h3>{selectedVideo.title}</h3>

                {/* Quality selector */}
                <div style={{ marginBottom: "10px" }}>
                  <label>Quality: </label>
                  <select
                    value={selectedQuality}
                    onChange={(e) => setSelectedQuality(e.target.value)}
                    style={{ padding: "5px", fontSize: "14px" }}
                  >
                    {videoUrls.hd_1080 && <option value="hd_1080">1080p</option>}
                    {videoUrls.hd_720 && <option value="hd_720">720p</option>}
                    {videoUrls.sd_480 && <option value="sd_480">480p</option>}
                    {videoUrls.sd_360 && <option value="sd_360">360p</option>}
                  </select>
                </div>

                <ReactPlayer
                  url={videoUrls[selectedQuality]}
                  controls={true}
                  width="100%"
                  height="auto"
                  playing={false}
                />
              </div>
            )}

            {selectedVideo && !videoUrls && selectedVideo.status !== "ready" && (
              <div className="video-player">
                <h3>{selectedVideo.title}</h3>
                <p>Video is currently {selectedVideo.status}. Please check back later.</p>
              </div>
            )}
          </div>
        )}
      </div>
    </div>
  );
}
