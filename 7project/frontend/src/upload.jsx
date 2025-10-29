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

  const preventDefault = (e) => {
    e.preventDefault();
    e.stopPropagation();
  };

  // dragging true
  const handleDragEnter = useCallback((e) => {
    preventDefault(e);
    setIsDragging(true);
  }, []);

  // dragging false
  const handleDragLeave = useCallback((e) => {
    preventDefault(e);
    setIsDragging(false);
  }, []);

  // file drop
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

  // manual file upload
  const handleFileChange = useCallback((e) => {
    const selectedFile = e.target.files[0];
    if (selectedFile && selectedFile.type.startsWith("video/")) {
      setFile(selectedFile);
      setUploadStatus(`File selected : ${selectedFile.name}`);
    } else {
      setUploadStatus("Please Upload a video file(MP4).");
    }
  }, []);

  // send file to backend file
  const handleUpload = useCallback(async () => {
    if (!file) {
      setUploadStatus("No file selected.");
      return;
    }

    if (!title.trim()) {
      setUploadStatus("Please enter a video title.");
      return;
    }

    // Check if user is authenticated
    if (!authUtils.isAuthenticated()) {
      setUploadStatus("Please login first.");
      navigate('/Auth');
      return;
    }

    const formData = new FormData();
    formData.append("file", file);
    formData.append("title", title);
    formData.append("is_public", isPublic);

    try {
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
      setUploadStatus(`Upload succeeded! Video ID: ${data.id}`);
      setFile(null);
      setTitle("");
      setIsPublic(true);
    } catch (error) {
      setUploadStatus(`Error: ${error.message}`);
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
                />
                <span>🌍 Public - Everyone can see this video</span>
              </label>
              <label className="toggle-option">
                <input
                  type="radio"
                  name="privacy"
                  checked={!isPublic}
                  onChange={() => setIsPublic(false)}
                />
                <span>🔒 Private - Only you can see this video</span>
              </label>
            </div>
          </div>

          {/* Drop zone */}
          <div
            className={`rectangle ${isDragging ? "dragging" : ""}`}
            onDragEnter={handleDragEnter}
            onDragOver={handleDragEnter}
            onDragLeave={handleDragLeave}
            onDrop={handleDrop}
            onClick={() => document.getElementById("file-input").click()}
          >
            <input
              type="file"
              id="file-input"
              accept="video/mp4,video/quicktime,video/x-msvideo"
              onChange={handleFileChange}
              style={{ display: "none" }}
            />
            <div className="upload-icon">📁</div>
            <div className="upload-text">
              {file ? `Selected: ${file.name}` : "Drop your video here"}
            </div>
            <div className="upload-subtext">
              {isDragging ? "Release to upload" : "or click to browse files"}
            </div>
          </div>

          {/* Upload button */}
          {file && (
            <button onClick={handleUpload} className="upload-button">
              Upload Video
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

