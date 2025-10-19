import React, { useState, useCallback } from "react";
import { useNavigate } from "react-router-dom";
import "./style.css";

export default function Upload() {
  const navigate = useNavigate();
  const [isDragging, setIsDragging] = useState(false);
  const [file, setFile] = useState(null);
  const [title, setTitle] = useState("");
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

    const formData = new FormData();
    formData.append("file", file);
    formData.append("title", title);

    try {
      setUploadStatus("Upload...");
      const token = localStorage.getItem("token");

      if (!token) {
        setUploadStatus("Please login first.");
        navigate('/Auth');
        return;
      }

      const response = await fetch("http://localhost:8082/api/v1/upload/video", {
        method: "POST",
        body: formData,
        headers: {
          Authorization: `Bearer ${token}`,
        },
      });

      if (!response.ok) {
        throw new Error("Upload failed");
      }

      const data = await response.json();
      setUploadStatus(`Upload succeeded! Video ID: ${data.video_id}`);
      setFile(null);
      setTitle("");
    } catch (error) {
      setUploadStatus(`Error: ${error.message}`);
    }
  }, [file, title, navigate]);

  return (
    <div className="upload">
      <div className="navigation">
        <div className="text-wrapper">VIDEOTUBE</div>
      </div>
      <div className="section">
        <div className="buttons">
          <button className="button">
            <div className="div">about us</div>
          </button>
          <button className="div-wrapper">
            <div className="text-wrapper-2">Informations</div>
          </button>
        </div>
        <div className="text-wrapper-3">Group20-project</div>
      </div>

      {/* Title input */}
      <div style={{ position: "absolute", left: "50%", transform: "translateX(-50%)", top: "200px", width: "600px" }}>
        <input
          type="text"
          placeholder="Enter video title"
          value={title}
          onChange={(e) => setTitle(e.target.value)}
          style={{
            width: "100%",
            padding: "12px",
            fontSize: "18px",
            borderRadius: "8px",
            border: "2px solid #000000",
          }}
        />
      </div>

      {/* Drop zone */}
      <div
        className={`rectangle ${isDragging ? "dragging" : ""}`}
        onDragEnter={handleDragEnter}
        onDragOver={handleDragEnter}
        onDragLeave={handleDragLeave}
        onDrop={handleDrop}
        onClick={() => document.getElementById("file-input").click()}
        style={{ cursor: "pointer", display: "flex", justifyContent: "center", alignItems: "center", top: "270px" }}
      >
        <input
          type="file"
          id="file-input"
          accept="video/mp4"
          onChange={handleFileChange}
          style={{ display: "none" }}
        />
        <div style={{ fontSize: "40px", color: "#000000", textAlign: "center" }}>
          {isDragging ? "Lâchez le fichier ici" : "Drop a file"}
        </div>
      </div>

      {/* Upload button */}
      {file && (
        <button
          onClick={handleUpload}
          style={{
            position: "absolute",
            left: "50%",
            transform: "translateX(-50%)",
            top: "700px",
            backgroundColor: "#000000",
            color: "#ffffff",
            border: "none",
            borderRadius: "8px",
            padding: "12px 24px",
            fontSize: "24px",
            cursor: "pointer",
          }}
        >
          Upload
        </button>
      )}

      {/* Upload status */}
      {uploadStatus && (
        <div
          style={{
            position: "absolute",
            left: "50%",
            transform: "translateX(-50%)",
            top: "760px",
            color: uploadStatus.includes("Erreur") ? "#d9534f" : "#000000",
            fontSize: "20px",
          }}
        >
          {uploadStatus}
        </div>
      )}
    </div>
  );
}
