// rentalService.js - Service for handling rental operations
import { apiService } from './api';

export const rentalService = {
  // Start a new rental
  async startRental(userId, scooterId) {
    try {
      const response = await apiService.startRental(userId, scooterId);
      return response;
    } catch (error) {
      console.error('Error starting rental:', error);
      throw error;
    }
  },

  // Complete a rental and submit a rating
  async completeRental(rentalId, scooterId, ratingData) {
    try {
      // First, end the rental
      const rentalResult = await apiService.endRental(rentalId, scooterId);
      
      // Then submit the rating
      const ratingResult = await apiService.submitRating({
        ...ratingData,
        rental_id: rentalId
      });
      
      return {
        rental: rentalResult,
        rating: ratingResult
      };
    } catch (error) {
      console.error('Error completing rental:', error);
      throw error;
    }
  },

  // Get current user's active rental
  async getActiveRental(userId) {
    try {
      // This would be implemented in the backend
      // For demo purposes, we'll return a mock response
      const response = {
        id: 'demo-rental-1',
        scooter_id: 'demo-scooter-1',
        user_id: userId,
        start_time: new Date().toISOString(),
        duration: 0 // in seconds
      };
      return response;
    } catch (error) {
      console.error('Error getting active rental:', error);
      throw error;
    }
  },

  // Extend rental duration
  async extendRental(rentalId, additionalMinutes = 15) {
    try {
      // This would be implemented in the backend
      // For demo purposes, we'll return a mock response
      const response = {
        id: rentalId,
        extended_by: additionalMinutes,
        new_end_time: new Date(Date.now() + additionalMinutes * 60000).toISOString()
      };
      return response;
    } catch (error) {
      console.error('Error extending rental:', error);
      throw error;
    }
  }
};

export default rentalService;