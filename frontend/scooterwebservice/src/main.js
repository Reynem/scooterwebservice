import { createApp } from 'vue'
import './index.css'
import App from './App.vue'
import Auth from './components/Auth.vue'
import { authService } from './services/authService'

// Check if user is authenticated
const isAuthenticated = !authService.isAuthenticated();

// Determine which component to mount
const app = createApp(isAuthenticated ? App : Auth);

app.mount('#app');
