// Auth utility functions for managing JWT tokens and authentication

const TOKEN_KEY = 'auth_token';
const USER_KEY = 'user_info';

export const authUtils = {
  // Save JWT token to localStorage
  saveToken: (token) => {
    localStorage.setItem(TOKEN_KEY, token);
  },

  // Get JWT token from localStorage
  getToken: () => {
    return localStorage.getItem(TOKEN_KEY);
  },

  // Remove JWT token from localStorage
  removeToken: () => {
    localStorage.removeItem(TOKEN_KEY);
    localStorage.removeItem(USER_KEY);
  },

  // Check if user is authenticated
  isAuthenticated: () => {
    const token = localStorage.getItem(TOKEN_KEY);
    return !!token;
  },

  // Get authorization header for API requests
  getAuthHeader: () => {
    const token = localStorage.getItem(TOKEN_KEY);
    return token ? { Authorization: `Bearer ${token}` } : {};
  },

  // Save user info
  saveUser: (user) => {
    localStorage.setItem(USER_KEY, JSON.stringify(user));
  },

  // Get user info
  getUser: () => {
    const user = localStorage.getItem(USER_KEY);
    return user ? JSON.parse(user) : null;
  },

  // Make authenticated API request
  authenticatedFetch: async (url, options = {}) => {
    const token = authUtils.getToken();

    const defaultHeaders = {
      'Content-Type': 'application/json',
      ...authUtils.getAuthHeader(),
    };

    // If options has headers, merge them
    const headers = {
      ...defaultHeaders,
      ...(options.headers || {}),
    };

    // Don't set Content-Type for FormData
    if (options.body instanceof FormData) {
      delete headers['Content-Type'];
    }

    return fetch(url, {
      ...options,
      headers,
    });
  },
};
