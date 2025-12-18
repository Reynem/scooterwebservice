// api.js - Service for API communication
import axios from 'axios';
import { authService } from "./authService"

// Create an Axios instance with default config
const apiClient = axios.create({
  baseURL: import.meta.env.VITE_API_BASE_URL || 'http://localhost', // Gateway base URL
  timeout: 10000,
  headers: {
    'Content-Type': 'application/json',
  }
});

// Request interceptor - добавляем токен
apiClient.interceptors.request.use(
  (config) => {
    // Retrieve token from localStorage (or Vuex store)
    const token = localStorage.getItem('authToken');
    if (token) {
      config.headers.Authorization = `Bearer ${token}`;
    }
    return config;
  },
  (error) => Promise.reject(error)
);

// Response interceptor - глобальная обработка ошибок
apiClient.interceptors.response.use(
  (response) => response,
  (error) => {
    if (error.response?.status === 401) {
      // Handle unauthorized access
      localStorage.removeItem('authToken');
      authService.authToken = null;
    }
    return Promise.reject(error);
  }
);

// API Service Functions
export const apiService = {
  // Get nearby scooters
  async getScootersNearby(latitude, longitude, radius = 5000) {
    try {
      const response = await apiClient.get('/api/v1/map/search', {
        params: {
          latitude,
          longitude,
          radius
        }
      });
      return response.data;
    } catch (error) {
      console.error('Error fetching nearby scooters:', error);
      throw error;
    }
  },

  // Start rental
  async startRental(userId, tripId, latitude = 0, longitude = 0) {
    try {
      const response = await apiClient.post('/api/v1/rent/start', {
        trip_id: tripId,
        user_id: userId,
        latitude,
        longitude
      });
      return response.data;
    } catch (error) {
      console.error('Error starting rental:', error);
      throw error;
    }
  },

  // End rental
  async endRental(tripId, userId, latitude = 0, longitude = 0) {
    try {
      const response = await apiClient.post('/api/v1/rent/finish', {
        trip_id: tripId,
        user_id: userId,
        latitude,
        longitude
      });
      return response.data;
    } catch (error) {
      console.error('Error ending rental:', error);
      throw error;
    }
  },

  // Get scooter rating
  async getScooterRating(scooterId) {
    try {
      const response = await apiClient.get('/api/v1/trip/rating', {
        params: {
          scooter_id: scooterId
        }
      });
      return response.data;
    } catch (error) {
      console.error('Error fetching scooter rating:', error);
      throw error;
    }
  },


  // Reserve scooter
  async reserveScooter(scooterId) {
    try {
      const response = await apiClient.post('/api/v1/rent/lock', {
        scooter_id: scooterId
      });
      return response.data;
    } catch (error) {
      console.error('Error reserving scooter:', error);
      throw error;
    }
  },

  // Register user
  async register(userData) {
    try {
      const response = await apiClient.post('/api/v1/user/register', userData);
      return response.data;
    } catch (error) {
      console.error('Error registering user:', error);
      throw error;
    }
  },

  // Login user
  async login(credentials) {
    try {
      const response = await apiClient.post('/api/v1/user/login', credentials);
      const { token } = response.data;
      if (token) localStorage.setItem('authToken', token);
      return response.data;
    } catch (error) {
      console.error('Error logging in:', error);
      throw error;
    }
  },

  // Get current user profile
  async getCurrentUser() {
    try {
      const response = await apiClient.get('/api/v1/user/profile');
      return response.data;
    } catch (error) {
      console.error('Error getting current user:', error);
      throw error;
    }
  }
};

export default apiService;