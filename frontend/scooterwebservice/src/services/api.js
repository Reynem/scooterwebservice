// api.js - Service for API communication
import axios from 'axios';

// Create an Axios instance with default config
const apiClient = axios.create({
  baseURL: import.meta.env.VITE_API_BASE_URL || 'http://localhost:8080/api',
  timeout: 10000,
  headers: {
    'Content-Type': 'application/json',
  }
});

// Request interceptor to add auth token if available
apiClient.interceptors.request.use(
  (config) => {
    // Retrieve token from localStorage (or Vuex store)
    const token = localStorage.getItem('authToken');
    if (token) {
      config.headers.Authorization = `Bearer ${token}`;
    }
    return config;
  },
  (error) => {
    return Promise.reject(error);
  }
);

// Response interceptor to handle errors globally
apiClient.interceptors.response.use(
  (response) => {
    return response;
  },
  (error) => {
    if (error.response?.status === 401) {
      // Handle unauthorized access
      localStorage.removeItem('authToken');
      window.location.href = '/login'; // Redirect to login
    }
    return Promise.reject(error);
  }
);

// API Service Functions
export const apiService = {
  // Get nearby scooters
  async getScootersNearby(latitude, longitude, radius = 5000) {
    try {
      const response = await apiClient.get('/scooters/nearby', {
        params: {
          lat: latitude,
          lng: longitude,
          radius: radius
        }
      });
      return response.data;
    } catch (error) {
      console.error('Error fetching nearby scooters:', error);
      throw error;
    }
  },

  // Get detailed rating for a specific scooter
  async getScooterRating(scooterId) {
    try {
      const response = await apiClient.get(`/scooters/${scooterId}/rating`);
      return response.data;
    } catch (error) {
      console.error(`Error fetching rating for scooter ${scooterId}:`, error);
      throw error;
    }
  },

  // Start rental
  async startRental(userId, scooterId) {
    try {
      const response = await apiClient.post('/rentals/start', {
        user_id: userId,
        scooter_id: scooterId
      });
      return response.data;
    } catch (error) {
      console.error(`Error starting rental for scooter ${scooterId}:`, error);
      throw error;
    }
  },

  // End rental
  async endRental(rentalId, scooterId) {
    try {
      const response = await apiClient.post('/rentals/end', {
        rental_id: rentalId,
        scooter_id: scooterId
      });
      return response.data;
    } catch (error) {
      console.error(`Error ending rental ${rentalId}:`, error);
      throw error;
    }
  },

  // Submit rating
  async submitRating(ratingData) {
    try {
      const response = await apiClient.post('/ratings', ratingData);
      return response.data;
    } catch (error) {
      console.error('Error submitting rating:', error);
      throw error;
    }
  },

  // Register user
  async register(userData) {
    try {
      const response = await apiClient.post('/auth/register', userData);
      return response.data;
    } catch (error) {
      console.error('Error registering user:', error);
      throw error;
    }
  },

  // Login user
  async login(credentials) {
    try {
      const response = await apiClient.post('/auth/login', credentials);
      // Store token in localStorage
      const { token } = response.data;
      if (token) {
        localStorage.setItem('authToken', token);
      }
      return response.data;
    } catch (error) {
      console.error('Error logging in:', error);
      throw error;
    }
  },

  // Get current user info
  async getCurrentUser() {
    try {
      const response = await apiClient.get('/users/me');
      return response.data;
    } catch (error) {
      console.error('Error getting current user:', error);
      throw error;
    }
  }
};

export default apiService;