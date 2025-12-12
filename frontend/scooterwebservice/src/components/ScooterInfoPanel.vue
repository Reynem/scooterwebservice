<template>
  <div v-if="scooter" class="space-y-6">
    <!-- Scooter Header -->
    <div class="border-b pb-4">
      <div class="flex justify-between items-start">
        <div>
          <h2 class="text-2xl font-bold text-gray-800">{{ scooter.name }}</h2>
          <p class="text-gray-600">ID: {{ scooter.id }}</p>
        </div>
        <div class="text-right">
          <div class="text-3xl font-bold text-indigo-600">{{ Math.floor(scooter.rating.overall) }}<span class="text-xl">★</span></div>
          <div class="text-sm text-gray-500">Средний рейтинг</div>
        </div>
      </div>
    </div>

    <!-- Battery and Distance Info -->
    <div class="grid grid-cols-2 gap-4">
      <div class="bg-blue-50 p-4 rounded-lg">
        <div class="text-sm text-gray-500">Заряд батареи</div>
        <div class="flex items-center mt-1">
          <div class="w-full bg-gray-200 rounded-full h-2.5">
            <div
              class="h-2.5 rounded-full"
              :class="getBatteryClass(scooter.current_charge)"
              :style="{ width: scooter.current_charge + '%' }"
            ></div>
          </div>
          <span class="ml-2 font-medium">{{ scooter.current_charge }}%</span>
        </div>
      </div>
      <div class="bg-green-50 p-4 rounded-lg">
        <div class="text-sm text-gray-500">Расстояние</div>
        <div class="text-xl font-bold mt-1">0.8 км</div>
      </div>
    </div>

    <!-- Rating Details -->
    <div>
      <h3 class="text-lg font-semibold text-gray-800 mb-3">Детали рейтинга</h3>
      <div class="space-y-3">
        <div v-for="(value, criterion) in scooter.rating.details" :key="criterion">
          <div class="flex justify-between items-center">
            <span class="capitalize-first">{{ getCriterionName(criterion) }}</span>
            <StarRating :rating="value" readonly @click="showComments(criterion)" />
          </div>
          <div v-if="expandedComments.includes(criterion)" class="mt-2 ml-2 text-sm text-gray-600">
            <div v-for="tag in getTagsForCriterion(criterion)" :key="tag" class="inline-block bg-gray-100 rounded-full px-3 py-1 mr-2 mb-1">
              {{ tag }}
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Tags/Comments -->
    <div>
      <h3 class="text-lg font-semibold text-gray-800 mb-3">Комментарии пользователей</h3>
      <div class="flex flex-wrap gap-2">
        <div v-for="tag in scooter.rating.tags" :key="tag" class="bg-gray-100 rounded-full px-3 py-1 text-sm">
          {{ tag }}
        </div>
        <div v-if="scooter.rating.tags.length === 0" class="text-gray-500 italic">Нет комментариев</div>
      </div>
    </div>

    <!-- Rental Controls -->
    <div v-if="isRentalMode" class="pt-4">
      <h3 class="text-lg font-semibold text-gray-800 mb-3">Аренда самоката</h3>
      <div class="space-y-3">
        <button
          @click="completeRental"
          :disabled="isProcessing"
          class="w-full bg-green-600 hover:bg-green-700 text-white font-bold py-3 px-4 rounded-lg transition-colors disabled:opacity-50"
        >
          {{ isProcessing ? 'Обработка...' : 'Завершить поездку и оценить' }}
        </button>
        <button
          @click="extendRental"
          :disabled="isProcessing"
          class="w-full bg-gray-200 hover:bg-gray-300 text-gray-800 font-bold py-3 px-4 rounded-lg transition-colors disabled:opacity-50"
        >
          Продлить аренду
        </button>
      </div>
    </div>
    <div v-else class="pt-4">
      <button
        @click="startRental"
        :disabled="isProcessing"
        class="w-full bg-indigo-600 hover:bg-indigo-700 text-white font-bold py-3 px-4 rounded-lg transition-colors disabled:opacity-50"
      >
        {{ isProcessing ? 'Обработка...' : 'Арендовать самокат' }}
      </button>
    </div>
  </div>
  <div v-else class="text-gray-500 italic">
    Выберите самокат на карте для просмотра информации
  </div>
</template>

<script setup>
import { ref } from 'vue';
import StarRating from './StarRating.vue';
import { rentalService } from '../services/rentalService';

// Define props
const props = defineProps({
  scooter: {
    type: Object,
    default: null
  },
  isRentalMode: {
    type: Boolean,
    default: false
  }
});

// Define emits
const emit = defineEmits(['start-rental', 'start-rating']);

// State
const expandedComments = ref([]);
const isProcessing = ref(false);

// Get battery color based on charge level
const getBatteryClass = (charge) => {
  if (charge >= 70) return 'bg-green-500';
  if (charge >= 40) return 'bg-yellow-500';
  return 'bg-red-500';
};

// Get display name for rating criterion
const getCriterionName = (criterion) => {
  const names = {
    clean: 'Чистота',
    control: 'Управляемость',
    speed: 'Скорость',
    brakes: 'Тормоза'
  };
  return names[criterion] || criterion;
};

// Get tags for a specific criterion
const getTagsForCriterion = (criterion) => {
  // In a real app, this would come from the API
  // For now, we'll just return a subset based on mock data
  if (props.scooter && props.scooter.rating) {
    return props.scooter.rating.tags.filter(tag => {
      // Simplified logic - in real app, tags would be associated with criteria
      if (criterion === 'clean') return tag.includes('чист') || tag.includes('грязн');
      if (criterion === 'speed') return tag.includes('быстр') || tag.includes('медлен');
      if (criterion === 'brakes') return tag.includes('тормоз');
      return false;
    });
  }
  return [];
};

// Show comments for a criterion
const showComments = (criterion) => {
  if (expandedComments.value.includes(criterion)) {
    expandedComments.value = expandedComments.value.filter(item => item !== criterion);
  } else {
    expandedComments.value.push(criterion);
  }
};

// Capitalize first letter of a string
const capitalizeFirst = (str) => {
  return str.charAt(0).toUpperCase() + str.slice(1);
};

// Start rental process
const startRental = async () => {
  if (!props.scooter) return;

  isProcessing.value = true;

  try {
    // In a real app, we would get the user ID from the auth store
    const userId = localStorage.getItem('userId') || 'demo-user';
    const result = await rentalService.startRental(userId, props.scooter.id);
    console.log('Rental started:', result);
    emit('start-rental', result);
  } catch (error) {
    console.error('Failed to start rental:', error);
    alert('Ошибка начала аренды: ' + error.message);
  } finally {
    isProcessing.value = false;
  }
};

// Complete rental process
const completeRental = async () => {
  if (!props.scooter) return;

  isProcessing.value = true;

  try {
    // In a real app, we would have a rental ID to complete the specific rental
    // For demo purposes, we'll just emit the event to show the rating form
    console.log('Completing rental for scooter:', props.scooter.id);
    emit('start-rating');
  } catch (error) {
    console.error('Failed to complete rental:', error);
    alert('Ошибка завершения аренды: ' + error.message);
  } finally {
    isProcessing.value = false;
  }
};

// Extend rental duration
const extendRental = async () => {
  if (!props.scooter) return;

  isProcessing.value = true;

  try {
    // In a real app, this would call an API endpoint to extend the rental
    // For demo purposes, we'll just show an alert
    console.log('Extending rental for scooter:', props.scooter.id);
    alert('Аренда продлена на 15 минут');
  } catch (error) {
    console.error('Failed to extend rental:', error);
    alert('Ошибка продления аренды: ' + error.message);
  } finally {
    isProcessing.value = false;
  }
};
</script>