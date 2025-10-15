import React from "react";
import avatar2 from "./image/avatar-2.svg";
import avatar from "./image/avatar.svg";
import image4 from "./image/image-4.png";
import image5 from "./image/image-5.png";
import image6 from "./image/image-6.png";
import image from "./image/image.svg";
import "./style.css";
import { Routes, Route, useNavigate } from 'react-router-dom'
import Auth from './auth.jsx'
import Upload from './upload.jsx'
import Video from './video.jsx'

export default function Index() {
  const navigate = useNavigate()

  const goToConnection = () => {
    navigate('/Auth')
  }
   const goToUpload = () => {
    navigate('/Upload')
  }
  const goToVideo = () => {
    navigate('/Video')
  }
  return (
     <Routes>
      {/* Home page */}
      <Route
        path="/"
        element={
                <div className="landing-page">
                  <div className="navigation">
                    <div className="items">
                    <button onClick={goToConnection} className="button">
                    <div className="text-wrapper">Connexion</div>
                    </button>
                    <button onClick={goToUpload} className="button_upload">
                    <div className="text-wrapper">Upload</div>
                    </button> </div>
                    <div className="div">VIDEOTUBE</div>
                    <div className="rounded-rectangle" />
                    </div> <div className="section">
                    <div className="buttons">
                    <button className="div-wrapper">
                    <div className="text-wrapper-2">about us</div>
                    </button> <button className="button-2">
                    <div className="text-wrapper-3">Informations</div>
                    </button> </div>
                    <div className="text-wrapper-4">Group20-project</div>
                    </div> <img className="image" alt="Image" src={image4} />
                    <img onClick={goToVideo} className="img" alt="Image" src={image5} /> 
                    <img className="image-2" alt="Image" src={image6} /> 
                    <div className="newest-entries"> Newest <br /> <br /> <br /> <br /> entries </div> </div>
       }
        />
        {/* Auth page */}
      <Route
        path="/Auth"
        element={<Auth />}
      />
      <Route
        path="/Upload"
        element={<Upload />}
      />
      <Route
        path="/Video"
        element={<Video />}
      />
    </Routes>
    
  );
};
