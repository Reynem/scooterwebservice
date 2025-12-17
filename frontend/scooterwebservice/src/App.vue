<script setup>
import { authService } from './services/authService';
import Auth from './components/Auth.vue';
import Home from './components/Home.vue';
</script>

<template>
  <Home v-if="authService.authToken" />
  <Auth v-else />
</template>