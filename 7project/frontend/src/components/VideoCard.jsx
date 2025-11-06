import React, { useState, useRef, useEffect } from "react";
import { useNavigate } from "react-router-dom";
import { API_ENDPOINTS } from "../config/api";
import "../style.css";

export default function VideoCard({ video }) {
  const navigate = useNavigate();
  const [isHovered, setIsHovered] = useState(false);
  const [previewUrl, setPreviewUrl] = useState(null);
  const [isLoadingPreview, setIsLoadingPreview] = useState(false);
  const videoRef = useRef(null);
  const hoverTimeoutRef = useRef(null);

  // Fetch preview URL when user hovers
  useEffect(() => {
    if (isHovered && !previewUrl && video.status === 'ready') {
      const fetchPreview = async () => {
        setIsLoadingPreview(true);
        try {
          const response = await fetch(API_ENDPOINTS.UPLOAD.STREAM_URLS(video.id));
          if (response.ok) {
            const data = await response.json();
            // Use the lowest quality for preview to save bandwidth
            const url = data.urls.sd_360 || data.urls.sd_480 || data.urls.hd_720;
            setPreviewUrl(url);
          }
        } catch (err) {
          console.error('Failed to fetch preview URL:', err);
        } finally {
          setIsLoadingPreview(false);
        }
      };

      // Delay fetching to avoid unnecessary requests on quick hover
      hoverTimeoutRef.current = setTimeout(fetchPreview, 500);
    }

    return () => {
      if (hoverTimeoutRef.current) {
        clearTimeout(hoverTimeoutRef.current);
      }
    };
  }, [isHovered, previewUrl, video.id, video.status]);

  // Play video on hover
  useEffect(() => {
    if (isHovered && videoRef.current && previewUrl) {
      videoRef.current.play().catch(err => {
        console.log('Video play failed:', err);
      });
    } else if (!isHovered && videoRef.current) {
      videoRef.current.pause();
      videoRef.current.currentTime = 0;
    }
  }, [isHovered, previewUrl]);

  const handleClick = () => {
    // Navigate to video page with the video ID
    navigate(`/Video?id=${video.id}`);
  };

  const formatDuration = (seconds) => {
    if (!seconds) return '';
    const mins = Math.floor(seconds / 60);
    const secs = seconds % 60;
    return `${mins}:${secs.toString().padStart(2, '0')}`;
  };

  const formatDate = (dateString) => {
    if (!dateString) return '';
    const date = new Date(dateString);
    const now = new Date();
    const diffTime = Math.abs(now - date);
    const diffDays = Math.floor(diffTime / (1000 * 60 * 60 * 24));

    if (diffDays === 0) return 'Today';
    if (diffDays === 1) return 'Yesterday';
    if (diffDays < 7) return `${diffDays} days ago`;
    if (diffDays < 30) return `${Math.floor(diffDays / 7)} weeks ago`;
    if (diffDays < 365) return `${Math.floor(diffDays / 30)} months ago`;
    return `${Math.floor(diffDays / 365)} years ago`;
  };

  return (
    <div
      className="video-card-hover"
      onMouseEnter={() => setIsHovered(true)}
      onMouseLeave={() => setIsHovered(false)}
      onClick={handleClick}
    >
      <div className="video-card-thumbnail">
        {/* Show video preview on hover if available */}
        {isHovered && previewUrl && video.status === 'ready' ? (
          <video
            ref={videoRef}
            className="video-card-preview"
            src={previewUrl}
            muted
            loop
            playsInline
          />
        ) : (
          <div className="video-card-thumbnail-static">
            {video.thumbnail_url ? (
              <img src={video.thumbnail_url} alt={video.title} />
            ) : (
              <div className="video-card-placeholder">
                <div className="video-icon">🎬</div>
              </div>
            )}
          </div>
        )}

        {/* Duration badge */}
        {video.duration && (
          <div className="video-duration-badge">
            {formatDuration(video.duration)}
          </div>
        )}

        {/* Status indicator */}
        {video.status !== 'ready' && (
          <div className="video-status-overlay">
            {video.status === 'processing' && '⏳ Processing'}
            {video.status === 'queued' && '⏸ Queued'}
          </div>
        )}

        {/* Hover overlay with quick info */}
        {isHovered && (
          <div className="video-hover-overlay">
            <div className="video-hover-info">
              <p className="video-hover-title">{video.title}</p>
              {video.description && (
                <p className="video-hover-description">
                  {video.description.length > 100
                    ? `${video.description.substring(0, 100)}...`
                    : video.description}
                </p>
              )}
              {/*<p className="video-hover-meta">*/}
              {/*  Click to watch • {video.is_public ? '🌍 Public' : '🔒 Private'}*/}
              {/*</p>*/}
            </div>
          </div>
        )}
      </div>

      <div className="video-card-content">
        <h3 className="video-card-title">{video.title}</h3>
        <p className="video-card-meta">
          {formatDate(video.created_at)}
          {video.file_size && ` • ${(video.file_size / (1024 * 1024)).toFixed(1)} MB`}
        </p>
      </div>
    </div>
  );
}
