import React from "react";
import avatar2 from "./avatar-2.svg";
import avatar from "./avatar.svg";
import image4 from "./image-4.png";
import image5 from "./image-5.png";
import image6 from "./image-6.png";
import image from "./image.svg";
import "./style.css";

export default function Index() {
  return (
    <div className="landing-page">
      <div className="cards">
        <div className="customer-quote">
          <p className="text-wrapper">
            “I never felt more alive than when I started using videotube”
          </p>

          <div className="avatar">
            <img className="img" alt="Avatar" src={avatar} />

            <div className="frame">
              <div className="div">Name</div>

              <div className="text-wrapper-2">Description</div>
            </div>
          </div>
        </div>

        <div className="customer-quote-2">
          <p className="text-wrapper">
            “A fantastic way to interact with others”
          </p>

          <div className="avatar">
            <img className="img" alt="Avatar" src={image} />

            <div className="frame">
              <div className="div">Name</div>

              <div className="text-wrapper-2">Description</div>
            </div>
          </div>
        </div>

        <div className="customer-quote-3">
          <p className="text-wrapper">“I enjoy watching cat videos”</p>

          <div className="avatar">
            <img className="img" alt="Avatar" src={avatar2} />

            <div className="frame">
              <div className="div">Name</div>

              <div className="text-wrapper-2">Description</div>
            </div>
          </div>
        </div>
      </div>

      <div className="navigation">
        <div className="items">
          <button className="button">
            <div className="text-wrapper-3">Connexion</div>
          </button>
        </div>

        <div className="text-wrapper-4">VIDEOTUBE</div>

        <div className="rounded-rectangle" />
      </div>

      <div className="section">
        <div className="buttons">
          <button className="div-wrapper">
            <div className="text-wrapper-5">about us</div>
          </button>

          <button className="button-2">
            <div className="text-wrapper-6">Informations</div>
          </button>
        </div>

        <div className="text-wrapper-7">Group20-project</div>
      </div>

      <img className="image" alt="Image" src={image4} />

      <img className="image-2" alt="Image" src={image5} />

      <img className="image-3" alt="Image" src={image6} />

      <div className="newest-entries">
        Newest
        <br />
        <br />
        <br />
        <br />
        entries
      </div>
    </div>
  );
};
