import React, { useState, useEffect } from "react";
import ReactPlayer from "react-player";
import "./style.css";

export default function VideoPlayerPage() {
  const [videos, setVideos] = useState([]);
  const [selectedVideo, setSelectedVideo] = useState(null);
  const [isLoading, setIsLoading] = useState(true);
  const [error, setError] = useState(null);

  // get videos from backend
  useEffect(() => {
    const fetchVideos = async () => {
      try {
        const token = localStorage.getItem("token");
        const response = await fetch("http://localhost:8082/api/v1/videos", {
          method: "GET",
          headers: {
            "Content-Type": "application/json",
            Authorization: `Bearer ${token}`,
          },
        });

        if (!response.ok) {
          throw new Error("failed to get videos");
        }

        const data = await response.json();
        setVideos(data);
      } catch (err) {
        setError(err.message);
      } finally {
        setIsLoading(false);
      }
    };

    fetchVideos();
  }, []);

  // Video selection
  const handleVideoSelect = (video) => {
    setSelectedVideo(video);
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
                  <p>{video.name}</p>
                </div>
              ))}
            </div>

            {/* Video player */}
            {selectedVideo && (
              <div className="video-player">
                <h3>{selectedVideo.name}</h3>
                <ReactPlayer
                  url={selectedVideo.url}
                  controls={true}
                  width="100%"
                  height="auto"
                />
              </div>
            )}
          </div>
        )}
      </div>
    </div>
  );
}
