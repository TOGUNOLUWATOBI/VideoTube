// Auth utility functions for managing JWT tokens and authentication

const TOKEN_KEY = 'token';
const USER_KEY = 'user';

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
    return !!localStorage.getItem(TOKEN_KEY);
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

  // Get authorization header for API requests
  getAuthHeader: () => {
    const token = authUtils.getToken();
    return token ? { Authorization: `Bearer ${token}` } : {};
  },

  // Make authenticated API request
  authenticatedFetch: async (url, options = {}) => {
    const headers = {
      'Content-Type': 'application/json',
      ...authUtils.getAuthHeader(),
      ...options.headers,
    };

    return fetch(url, {
      ...options,
      headers,
    });
  },
};

