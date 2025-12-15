import axios from 'axios';

// API service for Rental operations based on backend contracts

const API_BASE_URL = import.meta.env.VITE_API_URL || 'http://localhost:8080/api'; // Default API URL

// Enum for Trip Status matching backend
export const TripStatus = {
  RESERVED: 0,
  ACTIVE: 1,
  PAUSED: 2,
  FINISHED: 3,
  CANCELED: 4
};

// Convert status enum to string for display purposes
export const TripStatusToString = {
  [TripStatus.RESERVED]: 'reserved',
  [TripStatus.ACTIVE]: 'active',
  [TripStatus.PAUSED]: 'paused',
  [TripStatus.FINISHED]: 'finished',
  [TripStatus.CANCELED]: 'canceled'
};

class RentalService {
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

  // Reserve a scooter
  // Request: { user_id, scooter_id }
  // Response: { trip_id, status, reserved_at, expires_at }
  async reserveScooter(data) {
    try {
      const response = await this.api.post('/rental/reserve', data);
      return response.data;
    } catch (error) {
      console.error('Error reserving scooter:', error);
      throw error;
    }
  }

  // Start a trip
  // Request: { trip_id, user_id }
  // Response: { ...TripResponse }
  async startTrip(data) {
    try {
      const response = await this.api.post('/rental/start', data);
      return response.data;
    } catch (error) {
      console.error('Error starting trip:', error);
      throw error;
    }
  }
}

export default new RentalService();