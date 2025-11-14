import React, { useState, useEffect } from "react";
import { useNavigate } from 'react-router-dom';
import { authUtils } from './utils/auth.js';
import { API_ENDPOINTS } from './config/api.js';
import "./style.css";

export default function Topics() {
  const navigate = useNavigate();
  const [isLoggedIn, setIsLoggedIn] = useState(false);
  const [user, setUser] = useState(null);
  const [messagesByTopic, setMessagesByTopic] = useState({
    sports: [],
    art: [],
    gaming: [],
  });
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);

  // auth state verification
  const refreshAuthState = () => {
    const token = authUtils.getToken();
    const userData = authUtils.getUser();
    setIsLoggedIn(!!token);
    setUser(userData);
  };

  // fetch message from api
  const fetchMessages = async () => {
    try {
      setLoading(true);
      const topics = ["sports", "art", "gaming"];
      const organizedMessages = { sports: [], art: [], gaming: [] };

      for (const topic of topics) {
        const response = await fetch(API_ENDPOINTS.COMMENT.MESSAGES_BY_TOPIC(topic));
        if (!response.ok) {
          throw new Error(`HTTP error! status: ${response.status}`);
        }
        const messages = await response.json();
        organizedMessages[topic] = messages;
      }

      setMessagesByTopic(organizedMessages);
    } catch (err) {
      setError(`error when fecthing messages: ${err.message}`);
      console.error(err);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    refreshAuthState();
    fetchMessages();
    
    const interval = setInterval(fetchMessages, 100000);
    return () => clearInterval(interval);
  }, []);

  // navigate through discord channel
  const joinDiscord = (topic) => {
    const discordLinks = {
      sports: "https://discord.com/channels/1430203860458147933/1433091019234213998",
      art: "https://discord.com/channels/1430203860458147933/1433132147597643806",
      gaming: "https://discord.com/channels/1430203860458147933/1433091245495816324",
    };
    window.open(discordLinks[topic], "_blank");
  };

  return (
    <div className="topics-page">
      {/* Navigation */}
      <div className="navigation">
        <div className="nav-container">
          <div className="text-wrapper">VIDEOTUBE</div>
          <div className="items">
            <button onClick={() => navigate('/')} className="button">
                <div className="text-wrapper">Home</div>
            </button>

            {!isLoggedIn ? (
                <button onClick={() => navigate('/Auth')} className="button">
                <div className="text-wrapper">Login</div>
                </button>
            ) : (
                <div className="profile-dropdown-container">
                <button className="button profile-button">
                    <div className="text-wrapper">
                    {user?.username || 'Profile'} ▼
                    </div>
                </button>
                </div>
            )}
            </div>

        </div>
      </div>

      {/* Hero Section */}
      <div className="hero-section">
        <div className="hero-content">
          <h1 className="hero-title">Explore the Latest Topics</h1>
          <p className="hero-subtitle">
            Sports, Art, Video games and many more. Join the topics discussion on Discord !
          </p>
        </div>
      </div>

      {/* Sections Topic */}
      <div className="content-section">
        {loading ? (
          <div className="loading">Loading messages...</div>
        ) : error ? (
          <div className="error-message">{error}</div>
        ) : (
          <>
            {/* Section Sports */}
            <TopicSection
              title="Sports"
              messages={messagesByTopic.sports}
              onJoinDiscord={() => joinDiscord("sports")}
            />
            {/* Section Art */}
            <TopicSection
              title="Art"
              messages={messagesByTopic.art}
              onJoinDiscord={() => joinDiscord("art")}
            />
            {/* Section Video games */}
            <TopicSection
              title="Video games"
              messages={messagesByTopic.gaming}
              onJoinDiscord={() => joinDiscord("gaming")}
            />
          </>
        )}
      </div>

      {/* Footer */}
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
  );
}


function TopicSection({ title, messages, onJoinDiscord }) {
  return (
    <div className="topic-section">
      <div className="section-header">
        <h2 className="section-title">{title}</h2>
        <button onClick={onJoinDiscord} className="hero-btn secondary join-topic-btn">
  Join Topic
</button>

      </div>
      <div className="message-grid">
        {messages.length > 0 ? (
          messages.map((msg, index) => (
            <div key={index} className="message-card">
              <div className="message-header">
                <span className="message-author">{msg.author}</span>
                <span className="message-date">
                  {new Date(msg.timestamp).toLocaleDateString()}
                </span>
              </div>
              <p className="message-content">{msg.content}</p>
            </div>
          ))
        ) : (
          <div className="empty-state">
            <p>no message for the moment.</p>
          </div>
        )}
      </div>
    </div>
  );
}
