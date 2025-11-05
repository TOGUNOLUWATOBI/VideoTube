import React, { useState, useCallback } from "react";
import { useNavigate } from "react-router-dom";
import { authUtils } from "./utils/auth";
import { API_ENDPOINTS } from "./config/api";
import "./style.css";

export default function Upload() {
  const navigate = useNavigate();
  const [isDragging, setIsDragging] = useState(false);
  const [file, setFile] = useState(null);
  const [title, setTitle] = useState("");
  const [isPublic, setIsPublic] = useState(true);
  const [uploadStatus, setUploadStatus] = useState("");
  const [discordChannelID, setDiscordChannelID] = useState("");
  const [isUploading, setIsUploading] = useState(false);

  const preventDefault = (e) => {
    e.preventDefault();
    e.stopPropagation();
  };

  // Set dragging state to true when file enters drop area
  const handleDragEnter = useCallback((e) => {
    preventDefault(e);
    setIsDragging(true);
  }, []);

  // Set dragging state to false when file leaves drop area
  const handleDragLeave = useCallback((e) => {
    preventDefault(e);
    setIsDragging(false);
  }, []);

  // Handle dropped file
  const handleDrop = useCallback((e) => {
    preventDefault(e);
    setIsDragging(false);
    const droppedFile = e.dataTransfer.files[0];
    if (droppedFile && droppedFile.type.startsWith("video/")) {
      setFile(droppedFile);
      setUploadStatus(`File selected : ${droppedFile.name}`);
    } else {
      setUploadStatus("Please Upload a video file(MP4).");
    }
  }, []);

  // Handle manual file selection
  const handleFileChange = useCallback((e) => {
    const selectedFile = e.target.files[0];
    if (selectedFile && selectedFile.type.startsWith("video/")) {
      setFile(selectedFile);
      setUploadStatus(`File selected : ${selectedFile.name}`);
    } else {
      setUploadStatus("Please Upload a video file(MP4).");
    }
  }, []);

  // Create Discord channel via local service
  const createDiscordChannel = async (videoTitle) => {
    try {
      const response = await fetch(`${API_ENDPOINTS.COMMENT.CREATE_CHANNEL}?title=${encodeURIComponent(videoTitle)}`, {
        method: "POST",
      });

      if (!response.ok) {
        throw new Error(`Failed to create Discord channel: ${response.status}`);
      }

      const { channel_id } = await response.json();
      return channel_id;
    } catch (error) {
      console.error("Error creating Discord channel:", error);
      throw error;
    }
  };

  // Handle video upload to backend
  const handleUpload = useCallback(async () => {
    if (!file) {
      setUploadStatus("No file selected.");
      return;
    }

    if (!title.trim()) {
      setUploadStatus("Please enter a video title.");
      return;
    }

    // Ensure the user is authenticated
    if (!authUtils.isAuthenticated()) {
      setUploadStatus("Please login first.");
      navigate('/Auth');
      return;
    }

    const formData = new FormData();
    formData.append("file", file);
    formData.append("title", title);
    formData.append("is_public", isPublic.toString()); // convert boolean to string for backend

    try {
      setIsUploading(true);
      setUploadStatus("Uploading...");

      const response = await authUtils.authenticatedFetch(API_ENDPOINTS.UPLOAD.VIDEO, {
        method: "POST",
        body: formData,
      });

      if (!response.ok) {
        if (response.status === 401) {
          authUtils.removeToken();
          navigate('/Auth');
          return;
        }
        const errorData = await response.json();
        throw new Error(errorData.error || "Upload failed");
      }

      const data = await response.json();
      const videoId = data.id || data.video_id || "unknown";

      // Create Discord channel ONLY if video is PUBLIC
      if (isPublic) {
        try {
          const channelID = await createDiscordChannel(title);
          setDiscordChannelID(channelID);
          // Frontend hint: comments should be in English
          setUploadStatus(`Upload succeeded! Video ID: ${videoId}, Discord Channel ID: ${channelID}`);
        } catch (discordErr) {
          console.error("Discord channel creation failed:", discordErr);
          setUploadStatus(`Upload succeeded (public) but Discord channel creation failed.`);
        }
      } else {
        // Private videos: no Discord channel
        setUploadStatus(`Upload succeeded! Video ID: ${videoId} (private — no Discord channel created)`);
      }

      setFile(null);
      setTitle("");
      setIsPublic(true);
    } catch (error) {
      setUploadStatus(`Error: ${error.message}`);
    } finally {
      setIsUploading(false);
    }
  }, [file, title, isPublic, navigate]);

  return (
    <div className="upload">
      <div className="navigation">
        <div className="nav-container">
          <div className="text-wrapper">VIDEOTUBE</div>
          <div className="items">
            <button onClick={() => navigate('/')} className="button">
              <div className="text-wrapper">Home</div>
            </button>
            <button onClick={() => navigate('/Video')} className="button">
              <div className="text-wrapper">Videos</div>
            </button>
          </div>
        </div>
      </div>

      <div className="upload-container">
        <h1 className="page-title">Upload Your Video</h1>
        <p className="page-subtitle">Share your content with the world in HD quality</p>

        <div className="upload-card">
          {/* Title input */}
          <div className="title-input-container">
            <label>Video Title</label>
            <input
              type="text"
              placeholder="Give your video an awesome title"
              value={title}
              onChange={(e) => setTitle(e.target.value)}
              disabled={isUploading}
            />
          </div>

          {/* Privacy toggle */}
          <div className="title-input-container">
            <label>Privacy</label>
            <div className="privacy-toggle">
              <label className="toggle-option">
                <input
                  type="radio"
                  name="privacy"
                  checked={isPublic}
                  onChange={() => setIsPublic(true)}
                  disabled={isUploading}
                />
                <span>🌍 Public - Everyone can see this video</span>
              </label>
              <label className="toggle-option">
                <input
                  type="radio"
                  name="privacy"
                  checked={!isPublic}
                  onChange={() => setIsPublic(false)}
                  disabled={isUploading}
                />
                <span>🔒 Private - Only you can see this video</span>
              </label>
            </div>
          </div>

          {/* Drop zone */}
          <div
            className={`rectangle ${isDragging ? "dragging" : ""} ${isUploading ? "disabled" : ""}`}
            onDragEnter={isUploading ? undefined : handleDragEnter}
            onDragOver={isUploading ? undefined : handleDragEnter}
            onDragLeave={isUploading ? undefined : handleDragLeave}
            onDrop={isUploading ? undefined : handleDrop}
            onClick={isUploading ? undefined : () => document.getElementById("file-input").click()}
            style={{ cursor: isUploading ? "not-allowed" : "pointer", opacity: isUploading ? 0.6 : 1 }}
          >
            <input
              type="file"
              id="file-input"
              accept="video/mp4,video/quicktime,video/x-msvideo"
              onChange={handleFileChange}
              style={{ display: "none" }}
              disabled={isUploading}
            />
            <div className="upload-icon">📁</div>
            <div className="upload-text">
              {file ? `Selected: ${file.name}` : "Drop your video here"}
            </div>
            <div className="upload-subtext">
              {isDragging ? "Release to upload" : "or click to browse files"}
            </div>
          </div>

          {/* Upload button with loader */}
          {file && (
            <button
              onClick={handleUpload}
              className="upload-button"
              disabled={isUploading}
              style={{
                cursor: isUploading ? "not-allowed" : "pointer",
                opacity: isUploading ? 0.7 : 1
              }}
            >
              {isUploading ? (
                <>
                  <span className="spinner"></span>
                  <span style={{ marginLeft: "10px" }}>Uploading...</span>
                </>
              ) : (
                "Upload Video"
              )}
            </button>
          )}

          {/* Upload status */}
          {uploadStatus && (
            <div className={`upload-status ${uploadStatus.includes("Error") || uploadStatus.includes("failed") ? "error" : uploadStatus.includes("succeeded") ? "success" : ""}`}>
              {uploadStatus}
            </div>
          )}
        </div>
      </div>
    </div>
  );
}
