# Video Streaming Platform
**Group 20 - DAT515**

Welcome to VideoTube! It is a web application where you can share and watch videos. But it’s not just that—our goal is to make every video feel alive, allowing people to share their thoughts and discuss together through our comment service, which integrates Discord. Community is one of our top priorities.

## Team
- Romain Auchet
- Oluwatobi Togun

## Structure
- `6design/` - Design documentation drafts and assets
- `7project/` - Project implementation and documentation
- `7project/src/` - All the source code
- `meetings/` - Minutes of weekly meetings

## Link to the Deployed Version
[VideoTube Live](https://34.117.37.142.nip.io/)

## Project Functionalities
With our project, you can:  
- Upload videos  
- Watch videos  
- Change the quality of the video  
- Read and comment on topics via Discord integration  
- Comment on videos both on the website and via Discord  
- Upload private videos  

## How It Works
We have 4 main services running:

### Frontend
- Built with React and managed via npm

### Backend
- **Auth Service** – Handles user authentication and profiles  
- **Upload Service** – Handles video uploads and triggers transcoding  
- **Comment Service** – Handles comments, integrated with Discord
