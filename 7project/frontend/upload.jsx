import React from "react";
import "./upload.css";

export const Upload = () => {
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

      <div className="rectangle" />

      <div className="text-wrapper-4">Drop a file</div>

      <div className="text-wrapper-5">Upload</div>
    </div>
  );
};
