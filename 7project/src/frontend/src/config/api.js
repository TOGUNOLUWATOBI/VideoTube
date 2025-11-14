// API Configuration
// Use environment variable if available, otherwise fallback to window location
const getBaseUrl = () => {
  // Check if running in browser and has window.ENV with a valid API_BASE_URL
  if (typeof window !== 'undefined' && window.ENV && window.ENV.API_BASE_URL && window.ENV.API_BASE_URL.trim() !== '') {
    return window.ENV.API_BASE_URL;
  }
  // Fallback to current origin for development
  if (typeof window !== 'undefined') {
    return window.location.origin;
  }
  // Fallback for SSR or build time
  return 'http://localhost';
};

const BASE_URL = getBaseUrl();

const isLocal = BASE_URL.includes('localhost');

const API_CONFIG = {
  AUTH_SERVICE_URL: isLocal
      ? 'http://localhost:8081' // Local auth port
      : BASE_URL,

  UPLOAD_SERVICE_URL: isLocal
      ? 'http://localhost:8082' // Local upload port
      : BASE_URL,

  COMMENT_SERVICE_URL: isLocal
      ? 'http://localhost:18080' // Local comment port
      : BASE_URL,
};

// API endpoints
export const API_ENDPOINTS = {
  // Auth Service
  AUTH: {
    LOGIN: `${API_CONFIG.AUTH_SERVICE_URL}/api/v1/auth/login`,
    SIGNUP: `${API_CONFIG.AUTH_SERVICE_URL}/api/v1/auth/signup`,
    PROFILE: `${API_CONFIG.AUTH_SERVICE_URL}/api/v1/auth/profile`,
    VERIFY_EMAIL: `${API_CONFIG.AUTH_SERVICE_URL}/api/v1/auth/verify-email`,
    FORGOT_PASSWORD: `${API_CONFIG.AUTH_SERVICE_URL}/api/v1/auth/forgot-password`,
    RESET_PASSWORD: `${API_CONFIG.AUTH_SERVICE_URL}/api/v1/auth/reset-password`,
    REFRESH: `${API_CONFIG.AUTH_SERVICE_URL}/api/v1/auth/refresh`,
    GOOGLE_LOGIN: `${API_CONFIG.AUTH_SERVICE_URL}/api/v1/auth/google/login`,
    GOOGLE_CALLBACK: `${API_CONFIG.AUTH_SERVICE_URL}/api/v1/auth/google/callback`,
    MICROSOFT_LOGIN: `${API_CONFIG.AUTH_SERVICE_URL}/api/v1/auth/microsoft/login`,
    MICROSOFT_CALLBACK: `${API_CONFIG.AUTH_SERVICE_URL}/api/v1/auth/microsoft/callback`,
  },

  // Upload Service
  UPLOAD: {
    VIDEO: `${API_CONFIG.UPLOAD_SERVICE_URL}/api/v1/upload/video`,
    VIDEOS: `${API_CONFIG.UPLOAD_SERVICE_URL}/api/v1/upload/videos`,
    PUBLIC_VIDEOS: `${API_CONFIG.UPLOAD_SERVICE_URL}/api/v1/upload/public-videos`,
    VIDEO_BY_ID: (id) => `${API_CONFIG.UPLOAD_SERVICE_URL}/api/v1/upload/video/${id}`,
    STREAM_URLS: (id) => `${API_CONFIG.UPLOAD_SERVICE_URL}/api/v1/upload/video/${id}/stream-urls`,
    DELETE_VIDEO: (id) => `${API_CONFIG.UPLOAD_SERVICE_URL}/api/v1/upload/video/${id}`,
  },

  // Comment Service
  COMMENT: {
    MESSAGES: `${API_CONFIG.COMMENT_SERVICE_URL}/api/v1/comment/messages`,
    MESSAGES_BY_TOPIC: (topic) => `${API_CONFIG.COMMENT_SERVICE_URL}/api/v1/comment/messages?topic=${topic}`,
    MESSAGES_BY_CHANNEL: (channelId) => `${API_CONFIG.COMMENT_SERVICE_URL}/api/v1/comment/messages?channel_id=${channelId}`,
    CREATE_CHANNEL: `${API_CONFIG.COMMENT_SERVICE_URL}/api/v1/comment/create-channel`,
    CHANNEL_BY_TITLE: (title) => `${API_CONFIG.COMMENT_SERVICE_URL}/api/v1/comment/channel-by-title?title=${title}`,
    SEND_MESSAGE: `${API_CONFIG.COMMENT_SERVICE_URL}/api/v1/comment/send-message`,
    HEALTH: `${API_CONFIG.COMMENT_SERVICE_URL}/api/v1/comment/health`,
  },
};

export default API_CONFIG;
