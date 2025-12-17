<template>
  <div v-if="scooter" class="space-y-6">
    <!-- Scooter Header -->
    <div class="border-b pb-4">
      <div class="flex justify-between items-start">
        <div>
          <h2 class="text-2xl font-bold text-gray-800">{{ scooter.name }}</h2>
          <p class="text-gray-600">ID: {{ scooter.id }}</p>
        </div>
        <div v-if="ratingData" class="text-right">
          <div class="text-3xl font-bold text-indigo-600">
            {{ ratingData.overall?.stars || 0 }}<span class="text-xl">★</span>
          </div>
          <div class="text-sm text-gray-500">
            {{ ratingData.total_ratings || 0 }} оценок
          </div>
        </div>
      </div>
    </div>

    <!-- Battery and Status Info -->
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
        <div class="text-sm text-gray-500">Статус</div>
        <div class="text-lg font-bold mt-1">{{ getStatusText(scooter.status) }}</div>
      </div>
    </div>

    <!-- Rating Details -->
    <div v-if="ratingData && ratingData.categories">
      <h3 class="text-lg font-semibold text-gray-800 mb-3">Детали рейтинга</h3>
      <div class="space-y-3">
        <div v-for="category in ratingData.categories" :key="category.key">
          <div class="flex justify-between items-center">
            <span class="font-medium">{{ category.name }}</span>
            <div class="flex items-center">
              <div class="flex mr-2">
                <svg 
                  v-for="n in 5" 
                  :key="n"
                  class="w-5 h-5"
                  :class="n <= category.stars ? 'text-yellow-400' : 'text-gray-300'"
                  fill="currentColor" 
                  viewBox="0 0 20 20"
                >
                  <path d="M9.049 2.927c.3-.921 1.603-.921 1.902 0l1.07 3.292a1 1 0 00.95.69h3.462c.969 0 1.371 1.24.588 1.81l-2.8 2.034a1 1 0 00-.364 1.118l1.07 3.292c.3.921-.755 1.688-1.54 1.118l-2.8-2.034a1 1 0 00-1.175 0l-2.8 2.034c-.784.57-1.838-.197-1.539-1.118l1.07-3.292a1 1 0 00-.364-1.118L2.98 8.72c-.783-.57-.38-1.81.588-1.81h3.461a1 1 0 00.951-.69l1.07-3.292z" />
                </svg>
              </div>
              <span class="text-sm text-gray-600">{{ category.score.toFixed(1) }}</span>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Location Info -->
    <div class="bg-gray-50 p-4 rounded-lg">
      <div class="text-sm text-gray-500 mb-1">Координаты</div>
      <div class="text-sm">
        <span class="font-mono">{{ scooter.latitude.toFixed(6) }}, {{ scooter.longitude.toFixed(6) }}</span>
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
    <div v-else-if="scooter.status === 1" class="pt-4">
      <button
        @click="startRental"
        :disabled="isProcessing"
        class="w-full bg-indigo-600 hover:bg-indigo-700 text-white font-bold py-3 px-4 rounded-lg transition-colors disabled:opacity-50"
      >
        {{ isProcessing ? 'Обработка...' : 'Арендовать самокат' }}
      </button>
    </div>
    <div v-else class="pt-4">
      <div class="bg-yellow-50 border border-yellow-200 rounded-lg p-4 text-center">
        <p class="text-yellow-800">Самокат недоступен для аренды</p>
      </div>
    </div>
  </div>
  <div v-else class="text-gray-500 italic">
    Выберите самокат на карте для просмотра информации
  </div>
</template>

<script setup>
import { ref, watch } from 'vue';
import { apiService } from '../services/api';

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

const emit = defineEmits(['start-rental', 'start-rating']);

const ratingData = ref(null);
const isProcessing = ref(false);

// Load rating data when scooter changes
watch(() => props.scooter, async (newScooter) => {
  if (newScooter) {
    try {
      const rating = await apiService.getScooterRating(newScooter.id);
      ratingData.value = rating;
    } catch (error) {
      console.error('Failed to load rating:', error);
      ratingData.value = null;
    }
  }
}, { immediate: true });

const getBatteryClass = (charge) => {
  if (charge >= 70) return 'bg-green-500';
  if (charge >= 40) return 'bg-yellow-500';
  return 'bg-red-500';
};

const getStatusText = (status) => {
  const statusMap = {
    0: 'Неизвестно',
    1: 'Доступен',
    2: 'Арендован',
    3: 'Сломан'
  };
  return statusMap[status] || 'Неизвестно';
};

const startRental = async () => {
  if (!props.scooter) return;

  isProcessing.value = true;

  try {
    const userId = localStorage.getItem('userId');
    if (!userId) {
      alert('Пожалуйста, войдите в систему');
      return;
    }

    // Update scooter status to RENTED (2)
    await apiService.updateScooterStatus(props.scooter.id, 2);
    
    console.log('Rental started for scooter:', props.scooter.id);
    emit('start-rental', { scooter_id: props.scooter.id });
  } catch (error) {
    console.error('Failed to start rental:', error);
    alert('Ошибка начала аренды: ' + error.message);
  } finally {
    isProcessing.value = false;
  }
};

const completeRental = async () => {
  if (!props.scooter) return;

  isProcessing.value = true;

  try {
    // Update scooter status back to AVAILABLE (1)
    await apiService.updateScooterStatus(props.scooter.id, 1);
    
    console.log('Completing rental for scooter:', props.scooter.id);
    emit('start-rating');
  } catch (error) {
    console.error('Failed to complete rental:', error);
    alert('Ошибка завершения аренды: ' + error.message);
  } finally {
    isProcessing.value = false;
  }
};

const extendRental = async () => {
  if (!props.scooter) return;

  isProcessing.value = true;

  try {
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