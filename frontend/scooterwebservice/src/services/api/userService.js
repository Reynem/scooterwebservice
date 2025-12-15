import axios from 'axios';

// API service for User operations based on backend contracts

const API_BASE_URL = import.meta.env.VITE_API_URL || 'http://localhost:8080/api'; // Default API URL

class UserService {
  constructor() {
    this.api = axios.create({
      baseURL: API_BASE_URL,
      headers: {
        'Content-Type': 'application/json',
      }
    });
    
    // Add JWT token to requests if available
    this.api.interceptors.request.use(
      (config) => {
        const token = localStorage.getItem('jwt_token');
        if (token) {
          config.headers.Authorization = `Bearer ${token}`;
        }
        return config;
      },
      (error) => Promise.reject(error)
    );
  }

  // Register a new user
  // Request: { nickname, login, password }
  // Response: { id, jwt_token, success }
  async register(data) {
    try {
      const response = await this.api.post('/users/register', data);
      // Store token if registration is successful
      if (response.data.success && response.data.jwt_token) {
        localStorage.setItem('jwt_token', response.data.jwt_token);
      }
      return response.data;
    } catch (error) {
      console.error('Error registering user:', error);
      throw error;
    }
  }

  // Login user
  // Request: { login, password }
  // Response: { id, jwt_token, success }
  async login(data) {
    try {
      const response = await this.api.post('/users/login', data);
      // Store token if login is successful
      if (response.data.success && response.data.jwt_token) {
        localStorage.setItem('jwt_token', response.data.jwt_token);
      }
      return response.data;
    } catch (error) {
      console.error('Error logging in user:', error);
      throw error;
    }
  }

  // Get current user profile
  // Request: {}
  // Response: { id, nickname, login, balance, success }
  async getUser() {
    try {
      const response = await this.api.get('/users/profile');
      return response.data;
    } catch (error) {
      console.error('Error getting user profile:', error);
      throw error;
    }
  }

  // Update user profile
  // Request: { nickname, login, password }
  // Response: { success }
  async updateUser(data) {
    try {
      const response = await this.api.put('/users/profile', data);
      return response.data;
    } catch (error) {
      console.error('Error updating user:', error);
      throw error;
    }
  }

  // Delete user profile
  // Request: { confirmation }
  // Response: { success }
  async deleteUser(confirmation) {
    try {
      const response = await this.api.delete('/users/profile', {
        data: { confirmation }
      });
      // Remove token if user is deleted
      if (response.data.success) {
        localStorage.removeItem('jwt_token');
      }
      return response.data;
    } catch (error) {
      console.error('Error deleting user:', error);
      throw error;
    }
  }

  // Update user balance
  // Request: { id, amount, transaction_id, reason }
  // Response: { success, new_balance }
  async updateBalance(id, data) {
    try {
      const response = await this.api.post(`/users/${id}/balance`, data);
      return response.data;
    } catch (error) {
      console.error('Error updating balance:', error);
      throw error;
    }
  }

  // Get user balance
  // Request: { id }
  // Response: { success, balance }
  async getBalance(id) {
    try {
      const response = await this.api.get(`/users/${id}/balance`);
      return response.data;
    } catch (error) {
      console.error('Error getting balance:', error);
      throw error;
    }
  }

  // Validate JWT token
  // Request: { jwt_token }
  // Response: { id, valid }
  async validateToken(token) {
    try {
      const response = await this.api.post('/users/validate-token', { jwt_token: token });
      return response.data;
    } catch (error) {
      console.error('Error validating token:', error);
      throw error;
    }
  }
}

export default new UserService();