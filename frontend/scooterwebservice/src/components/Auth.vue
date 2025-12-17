<template>
  <div class="min-h-screen flex items-center justify-center bg-gray-50 py-12 px-4 sm:px-6 lg:px-8">
    <div class="max-w-md w-full space-y-8">
      <div>
        <h2 class="mt-6 text-center text-3xl font-extrabold text-gray-900">
          {{ isLogin ? 'Вход в ScooterShare' : 'Регистрация в ScooterShare' }}
        </h2>
      </div>
      
      <form class="mt-8 space-y-6" @submit.prevent="handleSubmit">
        <div class="rounded-md shadow-sm space-y-4">
          <div>
            <label for="email" class="block text-sm font-medium text-gray-700 mb-1">Email</label>
            <input 
              id="email" 
              name="email" 
              type="email" 
              required 
              v-model="email"
              class="appearance-none relative block w-full px-3 py-2 border border-gray-300 placeholder-gray-500 text-gray-900 rounded-md focus:outline-none focus:ring-indigo-500 focus:border-indigo-500 focus:z-10 sm:text-sm"
              placeholder="Email address"
            />
          </div>
          
          <div>
            <label for="password" class="block text-sm font-medium text-gray-700 mb-1">Пароль</label>
            <input 
              id="password" 
              name="password" 
              type="password" 
              required 
              v-model="password"
              class="appearance-none relative block w-full px-3 py-2 border border-gray-300 placeholder-gray-500 text-gray-900 rounded-md focus:outline-none focus:ring-indigo-500 focus:border-indigo-500 focus:z-10 sm:text-sm"
              placeholder="Password"
            />
          </div>
          
          <div v-if="!isLogin">
            <label for="confirmPassword" class="block text-sm font-medium text-gray-700 mb-1">Подтверждение пароля</label>
            <input 
              id="confirmPassword" 
              name="confirmPassword" 
              type="password" 
              required 
              v-model="confirmPassword"
              class="appearance-none relative block w-full px-3 py-2 border border-gray-300 placeholder-gray-500 text-gray-900 rounded-md focus:outline-none focus:ring-indigo-500 focus:border-indigo-500 focus:z-10 sm:text-sm"
              placeholder="Confirm Password"
            />
          </div>
        </div>

        <div>
          <button 
            type="submit" 
            :disabled="loading"
            class="group relative w-full flex justify-center py-2 px-4 border border-transparent text-sm font-medium rounded-md text-white bg-indigo-600 hover:bg-indigo-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-indigo-500 disabled:opacity-50"
          >
            <span class="absolute left-0 inset-y-0 flex items-center pl-3">
              <!-- Heroicon name: solid/lock-closed -->
              <svg class="h-5 w-5 text-indigo-500 group-hover:text-indigo-400" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 20 20" fill="currentColor" aria-hidden="true">
                <path fill-rule="evenodd" d="M5 9V7a5 5 0 0110 0v2a2 2 0 012 2v5a2 2 0 01-2 2H5a2 2 0 01-2-2v-5a2 2 0 012-2zm8-2v2H7V7a3 3 0 016 0z" clip-rule="evenodd" />
              </svg>
            </span>
            {{ loading ? 'Обработка...' : (isLogin ? 'Войти' : 'Зарегистрироваться') }}
          </button>
        </div>
        
        <div class="text-center">
          <button 
            type="button" 
            @click="toggleMode"
            class="text-indigo-600 hover:text-indigo-500 text-sm font-medium"
          >
            {{ isLogin ? 'Нет аккаунта? Зарегистрируйтесь' : 'Уже есть аккаунт? Войдите' }}
          </button>
        </div>
      </form>
      
      <div v-if="error" class="text-red-500 text-center text-sm">
        {{ error }}
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue';
import { authService } from '../services/authService';

// Reactive data
const email = ref('');
const password = ref('');
const confirmPassword = ref('');
const isLogin = ref(true);
const loading = ref(false);
const error = ref(null);

// Toggle between login and registration
const toggleMode = () => {
  isLogin.value = !isLogin.value;
  error.value = null;
};

// Handle form submission
const handleSubmit = async () => {
  error.value = null;
  loading.value = true;
  
  try {
    if (!isLogin.value) {
      // Validate passwords match for registration
      if (password.value !== confirmPassword.value) {
        error.value = 'Пароли не совпадают';
        return;
      }
      
      // Registration
      const userData = {
        login: email.value,
        nickname: email.value.split('@')[0],
        password: password.value
      };
      await authService.register(userData);
    } else {
      // Login
      const credentials = { login: email.value, password: password.value };
      await authService.login(credentials);
    }
    
    // Redirect to main app after successful auth
    window.location.href = '/';
  } catch (err) {
    console.error('Auth error:', err);
    error.value = err.response?.data?.message || 'Ошибка аутентификации';
  } finally {
    loading.value = false;
  }
};
</script>