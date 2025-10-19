import React, { useState } from "react";
import { useNavigate } from "react-router-dom";
import "./style.css";

export default function Auth() {
  const navigate = useNavigate();
  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState(null);
  const [isLoading, setIsLoading] = useState(false);

  const handleSubmit = async (e) => {
    e.preventDefault();
    setIsLoading(true);
    setError(null);

    try {
      const response = await fetch("http://localhost:8081/api/v1/auth/login", {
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
      localStorage.setItem("token", data.token); 
      navigate('/'); 
    } catch (err) {
      setError(err.message);
    } finally {
      setIsLoading(false);
    }
  };

  return (
    <div className="auth">
      <div className="navigation">
        <div className="text-wrapper">VIDEOTUBE</div>
      </div>
      <form onSubmit={handleSubmit}>
        <div className="div">Username</div>
        <input
          type="text"
          className="rectangle"
          value={username}
          onChange={(e) => setUsername(e.target.value)}
          required
        />
        <div className="text-wrapper-2">Password</div>
        <input
          type="password"
          className="rectangle-2"
          value={password}
          onChange={(e) => setPassword(e.target.value)}
          required
        />
        <button type="submit" className="text-wrapper-3" disabled={isLoading}>
          {isLoading ? "Login..." : "Login"}
        </button>
      </form>
      {error && <p className="error-message">{error}</p>}
      <div className="section">
        <div className="buttons">
          <button className="button">
            <div className="text-wrapper-4">about us</div>
          </button>
          <button className="div-wrapper">
            <div className="text-wrapper-5">Informations</div>
          </button>
        </div>
        <div className="text-wrapper-6">Group20-project</div>
      </div>
    </div>
  );
}