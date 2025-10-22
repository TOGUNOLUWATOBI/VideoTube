import React, { useState, useEffect } from "react";
import { useNavigate } from "react-router-dom";
import { authUtils } from "./utils/auth";
import "./style.css";

export default function Profile() {
  const navigate = useNavigate();
  const [user, setUser] = useState(null);
  const [isLoading, setIsLoading] = useState(true);

  useEffect(() => {
    const token = authUtils.getToken();
    if (!token) {
      navigate('/Auth');
      return;
    }

    const userData = authUtils.getUser();
    setUser(userData);
    setIsLoading(false);
  }, [navigate]);

  const handleLogout = () => {
    authUtils.removeToken();
    navigate('/');
  };

  if (isLoading) {
    return <div className="loading">Loading profile...</div>;
  }

  return (
    <div className="profile-page">
      <div className="navigation">
        <div className="nav-container">
          <div className="text-wrapper" onClick={() => navigate('/')} style={{ cursor: 'pointer' }}>
            VIDEOTUBE
          </div>
          <div className="items">
            <button onClick={() => navigate('/')} className="button">
              <div className="text-wrapper">Home</div>
            </button>
            <button onClick={handleLogout} className="button_upload">
              <div className="text-wrapper">Logout</div>
            </button>
          </div>
        </div>
      </div>

      <div className="profile-container">
        <div className="profile-card">
          <h1>My Profile</h1>
          <p className="profile-subtitle">Manage your account information</p>

          <div className="profile-info">
            <div className="profile-avatar">
              {user?.avatar_url ? (
                <img src={user.avatar_url} alt="Profile" />
              ) : (
                <div className="avatar-placeholder">
                  {user?.username?.charAt(0).toUpperCase() || '👤'}
                </div>
              )}
            </div>

            <div className="profile-details">
              <div className="profile-field">
                <label>Username</label>
                <div className="field-value">{user?.username || 'Not set'}</div>
              </div>

              <div className="profile-field">
                <label>Email</label>
                <div className="field-value">{user?.email || 'Not set'}</div>
              </div>

              <div className="profile-field">
                <label>Account Type</label>
                <div className="field-value">
                  {user?.provider ? `${user.provider.charAt(0).toUpperCase() + user.provider.slice(1)} Account` : 'Standard Account'}
                </div>
              </div>
            </div>
          </div>

          <div className="profile-actions">
            <button className="profile-btn secondary" onClick={() => navigate('/')}>
              Back to Home
            </button>
            <button className="profile-btn danger" onClick={handleLogout}>
              Logout
            </button>
          </div>
        </div>
      </div>
    </div>
  );
}

