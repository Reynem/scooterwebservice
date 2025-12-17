# Nginx Setup for Scooter Web Service

This document explains how to set up nginx as a reverse proxy for the scooter web service, serving the Vue.js frontend and routing API requests to the backend microservices.

## Overview

The setup consists of:
- Frontend: Vue.js application served by nginx by address localhost:80
- Backend: Gateway service (exposes all microservices on port 8080)
- Reverse Proxy: nginx handles static file serving and API request routing

## Configuration Files Created

1. `nginx.conf` - Nginx configuration file
2. `Dockerfile.nginx` - Dockerfile to build nginx container with frontend
3. `docker-compose.prod.yml` - Production-ready docker-compose with nginx

## Setup Instructions

### Development Environment

If you're developing and want to continue using Vite's development server:

1. Start the backend services:
   ```bash
   docker compose up -d gateway
   ```

2. Start the frontend separately:
   ```bash
   cd frontend/scooterwebservice
   npm install
   npm run dev
   ```

3. Access the frontend at `http://localhost:5173` (Vite default), API at `http://localhost:8080/api`

### Production Deployment

To run the complete application with nginx as reverse proxy:

1. Build and start all services:
   ```bash
   docker compose -f docker-compose.prod.yml up --build -d
   ```

2. Access the application at `http://localhost` (nginx serves frontend)
   - Frontend will be accessible at root path
   - API requests will be automatically routed to the backend

### Nginx Configuration Details

- Serves static files (HTML, CSS, JS, images) from `/usr/share/nginx/html`
- Routes requests to `/api/*` to the gateway service (`gateway-service:8080`)
- Handles Vue Router history mode with fallback of empty page
- Includes security headers
- Configures caching for static assets
- Sets up CORS headers(I am not sure they are right)
