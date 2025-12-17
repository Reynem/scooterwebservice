// authService.js - Service for user authentication
import { apiService } from './api';
import { ref } from 'vue';

export const authService = {
  authToken: ref(localStorage.getItem('authToken') || null),

  // Register a new user
  async register(userData) {
    try {
      const response = await apiService.register(userData);
      // Store token and user info
      if (response.token) {
        localStorage.setItem('authToken', response.token);
        localStorage.setItem('userId', response.user.id);
        this.authToken.value = response.token;
      }
      return response;
    } catch (error) {
      console.error('Registration error:', error);
      throw error;
    }
  },

  // Login user
  async login(credentials) {
    try {
      const response = await apiService.login(credentials);
      // Store token and user info
      if (response.token) {
        localStorage.setItem('authToken', response.token);
        localStorage.setItem('userId', response.user.id);
        this.authToken.value = response.token;
      }
      return response;
    } catch (error) {
      console.error('Login error:', error);
      throw error;
    }
  },

  // Logout user
  logout() {
    localStorage.removeItem('authToken');
    localStorage.removeItem('userId');
    localStorage.removeItem('activeRental');
    this.authToken.value = null;
  },
  
  // Get current user info
  async getCurrentUser() {
    if (!this.isAuthenticated()) {
      throw new Error('User not authenticated');
    }
    
    try {
      const response = await apiService.getCurrentUser();
      return response;
    } catch (error) {
      console.error('Error getting current user:', error);
      throw error;
    }
  }
};

export default authService;