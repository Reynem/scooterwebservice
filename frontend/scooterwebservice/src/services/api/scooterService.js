import axios from 'axios';

// API service for Scooter operations based on backend contracts

const API_BASE_URL = import.meta.env.VITE_API_URL || 'http://localhost:8080/api'; // Default API URL

// Enum for Scooter Status matching backend
export const ScooterStatus = {
  UNKNOWN: 0,
  AVAILABLE: 1,
  RENTED: 2,
  BROKEN: 3
};

// Convert status enum to string for display purposes
export const ScooterStatusToString = {
  [ScooterStatus.UNKNOWN]: 'unknown',
  [ScooterStatus.AVAILABLE]: 'available',
  [ScooterStatus.RENTED]: 'rented',
  [ScooterStatus.BROKEN]: 'broken'
};

// API methods for Scooter service
class ScooterService {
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

  // Create a new scooter
  // Request: { name, current_charge, latitude, longitude }
  // Response: { id, success }
  async createScooter(data) {
    try {
      const response = await this.api.post('/scooters', data);
      return response.data;
    } catch (error) {
      console.error('Error creating scooter:', error);
      throw error;
    }
  }

  // Get a specific scooter by ID
  // Request: { id }
  // Response: { scooter: { id, name, current_charge, latitude, longitude, status } }
  async getScooter(id) {
    try {
      const response = await this.api.get(`/scooters/${id}`);
      return response.data;
    } catch (error) {
      console.error('Error getting scooter:', error);
      throw error;
    }
  }

  // Get all available scooters
  // Request: {}
  // Response: { scooters: [...] }
  async getAllAvailable() {
    try {
      const response = await this.api.get('/scooters/available');
      return response.data;
    } catch (error) {
      console.error('Error getting available scooters:', error);
      throw error;
    }
  }

  // Update a scooter
  // Request: { id, name, current_charge, latitude, longitude, status }
  // Response: { success }
  async updateScooter(id, data) {
    try {
      const response = await this.api.put(`/scooters/${id}`, data);
      return response.data;
    } catch (error) {
      console.error('Error updating scooter:', error);
      throw error;
    }
  }

  // Delete a scooter
  // Request: { id }
  // Response: { success }
  async deleteScooter(id) {
    try {
      const response = await this.api.delete(`/scooters/${id}`);
      return response.data;
    } catch (error) {
      console.error('Error deleting scooter:', error);
      throw error;
    }
  }

  // Update scooter status
  // Request: { id, status }
  // Response: { success }
  async updateScooterStatus(id, status) {
    try {
      const response = await this.api.patch(`/scooters/${id}/status`, { status });
      return response.data;
    } catch (error) {
      console.error('Error updating scooter status:', error);
      throw error;
    }
  }

  // Update scooter location
  // Request: { id, latitude, longitude }
  // Response: { success }
  async updateScooterLocation(id, latitude, longitude) {
    try {
      const response = await this.api.patch(`/scooters/${id}/location`, { 
        latitude, 
        longitude 
      });
      return response.data;
    } catch (error) {
      console.error('Error updating scooter location:', error);
      throw error;
    }
  }
}

export default new ScooterService();