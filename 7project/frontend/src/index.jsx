import React, { useState, useEffect } from "react";
import image4 from "./image/image-4.png";
import image5 from "./image/image-5.png";
import image6 from "./image/image-6.png";
import "./style.css";
import { Routes, Route, useNavigate } from 'react-router-dom'
import Auth from './auth.jsx'
import Upload from './upload.jsx'
import Video from './video.jsx'
import Topics from './topics.jsx'
import OAuthCallback from './oauth-callback.jsx'
import Profile from './profile.jsx'
import { authUtils } from './utils/auth.js'


export default function Index() {
  const navigate = useNavigate()
  const [isLoggedIn, setIsLoggedIn] = useState(false)
  const [showProfileDropdown, setShowProfileDropdown] = useState(false)
  const [user, setUser] = useState(null)

  // Function to refresh auth state
  const refreshAuthState = () => {
    const token = authUtils.getToken()
    const userData = authUtils.getUser()
    setIsLoggedIn(!!token)
    setUser(userData)
  }

  // Check if user is logged in on component mount
  useEffect(() => {
    refreshAuthState()
  }, [])

  // Function to handle logout
  const handleLogout = () => {
    authUtils.removeToken()
    setIsLoggedIn(false)
    setUser(null)
    setShowProfileDropdown(false)
    navigate('/')
  }

  // Function to navigate to profile
  const handleProfileClick = () => {
    setShowProfileDropdown(false)
    navigate('/profile')
  }

  // Close dropdown when clicking outside
  useEffect(() => {
    const handleClickOutside = (event) => {
      if (showProfileDropdown && !event.target.closest('.profile-dropdown-container')) {
        setShowProfileDropdown(false)
      }
    }

    document.addEventListener('mousedown', handleClickOutside)
    return () => document.removeEventListener('mousedown', handleClickOutside)
  }, [showProfileDropdown])

  return (
    <Routes>
      {/* Home page */}
      <Route
        path="/"
        element={
          <div className="landing-page">
            <div className="navigation">
              <div className="nav-container">
                <div className="text-wrapper">VIDEOTUBE</div>
                <div className="items">
                  {!isLoggedIn ? (
                    <button onClick={() => navigate('/Auth')} className="button">
                      <div className="text-wrapper">Login</div>
                    </button>
                  ) : (
                    <div className="profile-dropdown-container">
                      <button
                        onClick={() => setShowProfileDropdown(!showProfileDropdown)}
                        className="button profile-button"
                      >
                        <div className="text-wrapper">
                          {user?.username || 'Profile'} ▼
                        </div>
                      </button>
                      {showProfileDropdown && (
                        <div className="profile-dropdown">
                          <button
                            onClick={handleProfileClick}
                            className="dropdown-item"
                          >
                            <span className="dropdown-icon">👤</span>
                            Manage Profile
                          </button>
                          <div className="dropdown-divider"></div>
                          <button
                            onClick={handleLogout}
                            className="dropdown-item logout"
                          >
                            <span className="dropdown-icon">🚪</span>
                            Logout
                          </button>
                        </div>
                      )}
                    </div>
                  )}
                  <button onClick={() => navigate('/Upload')} className="button_upload">
                    <div className="text-wrapper">Upload</div>
                  </button>
                  <button onClick={() => navigate('/topics')} className="button_upload">
    <div className="text-wrapper">Topics</div>
  </button>
                </div>
              </div>
            </div>

            <div className="hero-section">
              <div className="hero-content">
                <h1 className="hero-title">Share Your Videos with the World</h1>
                <p className="hero-subtitle">
                  Upload, transcode, and stream your videos in multiple qualities.
                  Professional video hosting made simple.
                </p>
                <div className="hero-buttons">
                  <button onClick={() => navigate('/Video')} className="hero-btn">
                    Browse Videos
                  </button>
                  <button onClick={() => navigate('/Upload')} className="hero-btn secondary">
                    Start Uploading
                  </button>
                </div>
              </div>
            </div>

            <div className="content-section">
              <div className="section-header">
                <h2 className="section-title">Featured Videos</h2>
                <p className="section-subtitle">
                  Discover amazing content from our community
                </p>
              </div>

              <div className="video-grid">
                <div className="video-card" onClick={() => navigate('/Video')}>
                  <img src={image4} alt="Featured Video 1" className="video-card-image" />
                  <div className="video-card-content">
                    <h3 className="video-card-title">Sample Video Title</h3>
                    <p className="video-card-meta">Click to explore videos</p>
                  </div>
                </div>
                <div className="video-card" onClick={() => navigate('/Video')}>
                  <img src={image5} alt="Featured Video 2" className="video-card-image" />
                  <div className="video-card-content">
                    <h3 className="video-card-title">Amazing Content</h3>
                    <p className="video-card-meta">Watch now in HD</p>
                  </div>
                </div>
                <div className="video-card" onClick={() => navigate('/Video')}>
                  <img src={image6} alt="Featured Video 3" className="video-card-image" />
                  <div className="video-card-content">
                    <h3 className="video-card-title">Latest Upload</h3>
                    <p className="video-card-meta">Multi-quality streaming</p>
                  </div>
                </div>
              </div>
            </div>

            <div className="section">
              <div className="buttons">
                <button className="div-wrapper">
                  <div className="text-wrapper-2">About Us</div>
                </button>
                <button className="div-wrapper">
                  <div className="text-wrapper-3">Contact</div>
                </button>
              </div>
              <div className="text-wrapper-4">Group20-project © 2025</div>
            </div>
          </div>
        }
      />

      {/* Auth page */}
      <Route path="/Auth" element={<Auth />} />

      {/* Upload page */}
      <Route path="/Upload" element={<Upload />} />

      {/* Video page */}
      <Route path="/Video" element={<Video />} />

      {/* OAuth Callback page */}
      <Route path="/oauth-callback" element={<OAuthCallback />} />

      {/* Profile page */}
      <Route path="/profile" element={<Profile />} />
      <Route path="/topics" element={<Topics />} />
    </Routes>
  );
}
