// API Services Index - Export all API services

import scooterService from './scooterService';
import userService from './userService';
import rentalService from './rentalService';

export {
  scooterService,
  userService,
  rentalService
};

// Export status enums
export { ScooterStatus, ScooterStatusToString } from './scooterService';
export { TripStatus, TripStatusToString } from './rentalService';