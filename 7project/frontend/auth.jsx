import React from "react";
import "./auth.css";

export const Auth = () => {
  return (
    <div className="auth">
      <div className="navigation">
        <div className="text-wrapper">VIDEOTUBE</div>
      </div>

      <div className="div">Username</div>

      <div className="rectangle" />

      <div className="text-wrapper-2">Password</div>

      <div className="rectangle-2" />

      <div className="text-wrapper-3">Create a account</div>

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
};
