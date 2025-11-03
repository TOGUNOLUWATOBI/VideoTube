// API Configuration
const API_CONFIG = {
  AUTH_SERVICE_URL: 'https://35.223.255.239.nip.io',
  UPLOAD_SERVICE_URL: 'https://35.223.255.239.nip.io',
  VIDEO_SERVICE_URL: 'http://localhost:8083', // for future use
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
};

export default API_CONFIG;
