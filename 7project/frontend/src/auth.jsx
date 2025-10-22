import React, { useState, useEffect } from "react";
import { useNavigate, useSearchParams } from "react-router-dom";
import { authUtils } from "./utils/auth";
import { API_ENDPOINTS } from "./config/api";
import "./style.css";

export default function Auth() {
  const navigate = useNavigate();
  const [searchParams] = useSearchParams();
  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState(null);
  const [isLoading, setIsLoading] = useState(false);

  // Check if user came back from OAuth callback with a token
  useEffect(() => {
    const token = searchParams.get('token');
    if (token) {
      authUtils.saveToken(token);
      // Force reload to refresh state
      window.location.href = '/';
    }
  }, [searchParams]);

  const handleSubmit = async (e) => {
    e.preventDefault();
    setIsLoading(true);
    setError(null);

    try {
      const response = await fetch(API_ENDPOINTS.AUTH.LOGIN, {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
        },
        body: JSON.stringify({ username, password }),
      });

      if (!response.ok) {
        const errorData = await response.json();
        throw new Error(errorData.message || "Auth failed");
      }

      const data = await response.json();

      // Save token using auth utility
      authUtils.saveToken(data.token);

      // Optionally save user info if available
      if (data.user) {
        authUtils.saveUser(data.user);
      }

      // Force reload to refresh state
      window.location.href = '/';
    } catch (err) {
      setError(err.message);
    } finally {
      setIsLoading(false);
    }
  };

  // Handle OAuth login
  const handleOAuthLogin = async (provider) => {
    try {
      // Step 1: Get OAuth URL from backend
      const loginUrl = provider === 'google'
        ? API_ENDPOINTS.AUTH.GOOGLE_LOGIN
        : API_ENDPOINTS.AUTH.MICROSOFT_LOGIN;

      const response = await fetch(loginUrl, {
        method: 'GET',
        credentials: 'include', // Important for cookies (state)
      });

      if (!response.ok) {
        throw new Error('Failed to get OAuth URL');
      }

      const data = await response.json();
      const { url } = data;

      // Step 2: Open OAuth provider in popup or redirect
      const width = 500;
      const height = 600;
      const left = window.screenX + (window.outerWidth - width) / 2;
      const top = window.screenY + (window.outerHeight - height) / 2;

      const popup = window.open(
        url,
        'OAuth Login',
        `width=${width},height=${height},left=${left},top=${top}`
      );

      // Step 3: Listen for the callback
      const handleOAuthCallback = async (event) => {
        // Verify the origin for security
        if (event.origin !== window.location.origin) {
          return;
        }

        if (event.data.type === 'oauth-callback') {
          const { code, state: returnedState } = event.data;

          // Close the popup
          if (popup) {
            popup.close();
          }

          // Step 4: Send code to backend to exchange for tokens
          try {
            const callbackUrl = provider === 'google'
              ? API_ENDPOINTS.AUTH.GOOGLE_CALLBACK
              : API_ENDPOINTS.AUTH.MICROSOFT_CALLBACK;

            const callbackResponse = await fetch(callbackUrl, {
                method: 'POST',
                headers: {
                  'Content-Type': 'application/json',
                },
                credentials: 'include', // Include cookies for state verification
                body: JSON.stringify({ code, state: returnedState }),
              }
            );

            if (!callbackResponse.ok) {
              const errorData = await callbackResponse.json();
              throw new Error(errorData.error || 'OAuth callback failed');
            }

            const tokenData = await callbackResponse.json();

            // Save token and user info
            authUtils.saveToken(tokenData.access_token);
            if (tokenData.user) {
              authUtils.saveUser(tokenData.user);
            }

            // Force reload to refresh state in parent component
            window.location.href = '/';
          } catch (err) {
            setError(err.message);
          } finally {
            // Remove event listener
            window.removeEventListener('message', handleOAuthCallback);
          }
        }
      };

      window.addEventListener('message', handleOAuthCallback);

      // Fallback: Check if popup was blocked
      if (!popup || popup.closed) {
        setError('Popup was blocked. Please allow popups for this site.');
        window.removeEventListener('message', handleOAuthCallback);
      }
    } catch (err) {
      setError(err.message);
    }
  };

  return (
    <div className="auth">
      <div className="navigation">
        <div className="nav-container">
          <div className="text-wrapper">VIDEOTUBE</div>
          <div className="items">
            <button onClick={() => navigate('/')} className="button">
              <div className="text-wrapper">Home</div>
            </button>
          </div>
        </div>
      </div>

      <div className="auth-container">
        <h1>Welcome Back</h1>
        <p className="auth-subtitle">Sign in to continue to VideoTube</p>

        {/* SSO Buttons */}
        <div className="sso-buttons">
          <button
            onClick={() => handleOAuthLogin('google')}
            className="sso-button google"
            type="button"
          >
            <svg className="sso-icon" viewBox="0 0 24 24" xmlns="http://www.w3.org/2000/svg">
              <path d="M22.56 12.25c0-.78-.07-1.53-.2-2.25H12v4.26h5.92c-.26 1.37-1.04 2.53-2.21 3.31v2.77h3.57c2.08-1.92 3.28-4.74 3.28-8.09z" fill="#4285F4"/>
              <path d="M12 23c2.97 0 5.46-.98 7.28-2.66l-3.57-2.77c-.98.66-2.23 1.06-3.71 1.06-2.86 0-5.29-1.93-6.16-4.53H2.18v2.84C3.99 20.53 7.7 23 12 23z" fill="#34A853"/>
              <path d="M5.84 14.09c-.22-.66-.35-1.36-.35-2.09s.13-1.43.35-2.09V7.07H2.18C1.43 8.55 1 10.22 1 12s.43 3.45 1.18 4.93l2.85-2.22.81-.62z" fill="#FBBC05"/>
              <path d="M12 5.38c1.62 0 3.06.56 4.21 1.64l3.15-3.15C17.45 2.09 14.97 1 12 1 7.7 1 3.99 3.47 2.18 7.07l3.66 2.84c.87-2.6 3.3-4.53 6.16-4.53z" fill="#EA4335"/>
            </svg>
            Continue with Google
          </button>

          <button
            onClick={() => handleOAuthLogin('microsoft')}
            className="sso-button microsoft"
            type="button"
          >
            <svg className="sso-icon" viewBox="0 0 24 24" xmlns="http://www.w3.org/2000/svg">
              <path fill="#f25022" d="M1 1h10v10H1z"/>
              <path fill="#00a4ef" d="M13 1h10v10H13z"/>
              <path fill="#7fba00" d="M1 13h10v10H1z"/>
              <path fill="#ffb900" d="M13 13h10v10H13z"/>
            </svg>
            Continue with Microsoft
          </button>
        </div>

        <div className="divider">
          <span>or</span>
        </div>

        <form onSubmit={handleSubmit}>
          <div className="form-group">
            <label className="form-label">Username</label>
            <input
              type="text"
              value={username}
              onChange={(e) => setUsername(e.target.value)}
              placeholder="Enter your username"
              required
            />
          </div>

          <div className="form-group">
            <label className="form-label">Password</label>
            <input
              type="password"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              placeholder="Enter your password"
              required
            />
          </div>

          <button type="submit" disabled={isLoading}>
            {isLoading ? "Signing in..." : "Sign In"}
          </button>
        </form>

        {error && <p className="error-message">{error}</p>}
      </div>
    </div>
  );
}