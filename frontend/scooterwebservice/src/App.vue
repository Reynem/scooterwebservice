<script setup>
import { ref } from 'vue';
import MapView from './components/MapView.vue';
import ScooterInfoPanel from './components/ScooterInfoPanel.vue';
import RatingForm from './components/RatingForm.vue';

// Application state
const selectedScooter = ref(null);
const activeTab = ref('map'); // 'map', 'info', 'rental', 'rating'
const isRatingVisible = ref(false);
const activeRental = ref(null); // Track active rental if any

// Function to handle scooter selection
const handleScooterSelect = (scooter) => {
  selectedScooter.value = scooter;
  activeTab.value = 'info';
};

// Function to handle rental start
const handleRentalStart = (rentalData) => {
  activeRental.value = rentalData;
  activeTab.value = 'rental';
  // Store rental in local storage or state management as needed
  localStorage.setItem('activeRental', JSON.stringify(rentalData));
};

// Function to show rating form after ride completion
const showRatingForm = () => {
  activeTab.value = 'rating';
  isRatingVisible.value = true;
};

// Function to close rating form
const closeRatingForm = () => {
  isRatingVisible.value = false;
  selectedScooter.value = null;
  activeTab.value = 'map';
  // Clear active rental
  activeRental.value = null;
  localStorage.removeItem('activeRental');
};
</script>

<template>
  <div class="flex flex-col h-screen bg-gray-100">
    <!-- Header -->
    <header class="bg-white shadow p-4">
      <div class="container mx-auto flex justify-between items-center">
        <h1 class="text-2xl font-bold text-indigo-700">ScooterShare</h1>
        <nav>
          <ul class="flex space-x-4">
            <li>
              <button
                :class="{'bg-indigo-600 text-white': activeTab === 'map', 'hover:bg-gray-200': activeTab !== 'map'}"
                class="px-4 py-2 rounded-md transition-colors"
                @click="activeTab = 'map'"
              >
                Карта
              </button>
            </li>
            <li>
              <button
                :class="{'bg-indigo-600 text-white': activeTab === 'info', 'hover:bg-gray-200': activeTab !== 'info'}"
                class="px-4 py-2 rounded-md transition-colors"
                @click="activeTab = 'info'"
                :disabled="!selectedScooter"
              >
                Информация
              </button>
            </li>
            <li v-if="activeRental">
              <button
                :class="{'bg-indigo-600 text-white': activeTab === 'rental', 'hover:bg-gray-200': activeTab !== 'rental'}"
                class="px-4 py-2 rounded-md transition-colors"
                @click="activeTab = 'rental'"
              >
                Аренда (активна)
              </button>
            </li>
            <li>
              <button
                :class="{'bg-indigo-600 text-white': activeTab === 'rating', 'hover:bg-gray-200': activeTab !== 'rating'}"
                class="px-4 py-2 rounded-md transition-colors"
                @click="activeTab = 'rating'"
              >
                Оценка
              </button>
            </li>
          </ul>
        </nav>
      </div>
    </header>

    <!-- Main Content Area -->
    <main class="flex-1 flex overflow-hidden">
      <!-- Map View -->
      <div v-if="activeTab === 'map'" class="w-full h-full">
        <MapView @scooter-select="handleScooterSelect" />
      </div>

      <!-- Information Panel -->
      <div v-if="activeTab === 'info' || activeTab === 'rental'" class="w-full h-full flex">
        <div class="w-1/3 p-4 bg-white overflow-y-auto">
          <ScooterInfoPanel
            :scooter="selectedScooter"
            :is-rental-mode="activeTab === 'rental'"
            @start-rental="handleRentalStart"
            @start-rating="showRatingForm"
          />
        </div>
        <div class="w-2/3">
          <MapView
            :selected-scooter-id="selectedScooter?.id"
            @scooter-select="handleScooterSelect"
          />
        </div>
      </div>

      <!-- Rating Form -->
      <div v-if="activeTab === 'rating' && isRatingVisible" class="w-full h-full bg-white p-4">
        <div class="max-w-4xl mx-auto">
          <div class="flex justify-between items-center mb-6">
            <h2 class="text-2xl font-bold text-gray-800">Оцените самокат</h2>
            <button
              @click="closeRatingForm"
              class="text-gray-500 hover:text-gray-700"
            >
              Закрыть
            </button>
          </div>
          <RatingForm
            :scooter="selectedScooter"
            @rating-submit="closeRatingForm"
            @rating-cancel="closeRatingForm"
          />
        </div>
      </div>
    </main>

    <!-- Footer -->
    <footer class="bg-white py-4 px-6 border-t">
      <div class="container mx-auto text-center text-gray-600">
        © 2025 ScooterShare - Сервис аренды электросамокатов
      </div>
    </footer>
  </div>
</template>

<style scoped>
/* The global styles are already defined in style.css */
</style>
