import React from "react";
import { useNavigate } from "react-router-dom";
import "./style.css";

export default function Contact() {
  const navigate = useNavigate();

  return (
    <>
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

      {/* Contact page content */}
      <div className="contact-page">
        <div className="contact-container">
          <h1 className="contact-title">Contact Us</h1>
          <p className="contact-subtitle">
            Have a question, suggestion, or partnership opportunity? Feel free to reach out!
          </p>

          <div className="contact-content">
            <div className="contact-card">
              <h2 className="contact-card-title">Get in Touch</h2>
              <p className="contact-card-description">
                We're here to help! Contact us directly via email.
              </p>

              <div className="contact-details">
                <div className="contact-item">
                  <div className="contact-icon">📧</div>
                  <div className="contact-info">
                    <h3 className="contact-info-title">Email</h3>
                    <a
                      href="mailto:roauc6672@uis.no"
                      className="contact-info-link"
                    >
                      roauc6672@uis.no
                    </a>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </>
  );
}
