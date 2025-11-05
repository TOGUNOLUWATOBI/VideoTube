import React from "react";
import { useNavigate } from "react-router-dom";
import "./style.css";

export default function AboutUs() {
  const navigate = useNavigate();

  return (
    <>
      {/* Header */}
      <div className="navigation">
        <div className="nav-container">
          <div className="text-wrapper" onClick={() => navigate("/")}>
            VIDEOTUBE
          </div>
          <div className="items">
            <button onClick={() => navigate("/")} className="button">
              <div className="text-wrapper">Home</div>
            </button>
            <button onClick={() => navigate("/Upload")} className="button_upload">
              <div className="text-wrapper">Upload</div>
            </button>
            <button onClick={() => navigate("/topics")} className="button_upload">
              <div className="text-wrapper">Topics</div>
            </button>
          </div>
        </div>
      </div>

      {/* About Us page content */}
      <div className="about-us-page">
        <div className="about-us-container">
          <h1 className="about-us-title">About Us</h1>
          <p className="about-us-subtitle">
            Welcome to VideoTube, the video-sharing platform designed for creators and enthusiasts.
          </p>

          <div className="about-us-content">
            <div className="about-us-section">
              <h2 className="section-title">Our Mission</h2>
              <p className="section-text">
                At VideoTube, our mission is to make video sharing accessible, seamless, and professional.
                We believe everyone should be able to share their creations with the world, without compromising on quality.
              </p>
            </div>

            <div className="about-us-section">
              <h2 className="section-title">Our Team</h2>
              <p className="section-text">
                We are a team of developers, designers, and video enthusiasts united by the desire to create an intuitive and powerful platform.
                Each team member brings unique expertise to deliver the best possible experience.
              </p>
            </div>

            <div className="about-us-section">
              <h2 className="section-title">Our Values</h2>
              <ul className="values-list">
                <li><strong>Transparency:</strong> We believe in clear and honest communication with our users.</li>
                <li><strong>Innovation:</strong> We constantly seek to improve our platform with the latest technologies.</li>
                <li><strong>Community:</strong> We put our users at the heart of every decision.</li>
              </ul>
            </div>
          </div>
        </div>
      </div>
    </>
  );
}
