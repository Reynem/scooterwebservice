<template>
  <div class="relative h-full w-full">
    <div id="map" class="h-full w-full z-0"></div>

    <div v-if="loading" class="absolute inset-0 bg-white/70 z-1000 flex items-center justify-center">
      <div class="text-lg font-semibold text-gray-700">Загрузка самокатов...</div>
    </div>

    <div class="absolute bottom-6 left-4 bg-white p-3 rounded-lg shadow-md z-1000">
      <div class="flex space-x-4">
        <div class="flex items-center">
          <div class="w-4 h-4 rounded-full bg-green-500 mr-2"></div>
          <span class="text-xs">Заряд >70%</span>
        </div>
        <div class="flex items-center">
          <div class="w-4 h-4 rounded-full bg-yellow-500 mr-2"></div>
          <span class="text-xs">Заряд 40-70%</span>
        </div>
        <div class="flex items-center">
          <div class="w-4 h-4 rounded-full bg-red-500 mr-2"></div>
          <span class="text-xs">Заряд &lt;40%</span>
        </div>
      </div>
    </div>

    <div v-if="error" class="absolute top-4 left-1/2 transform -translate-x-1/2 bg-red-100 border border-red-400 text-red-700 px-4 py-3 rounded-lg z-1000">
      {{ error }}
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, watch } from 'vue';
import { apiService } from '../services/api';
import 'leaflet/dist/leaflet.css'; // Импорт стилей карты
import L from 'leaflet'; // Импорт самой библиотеки

const props = defineProps({
  selectedScooterId: {
    type: String,
    default: null
  }
});

const emit = defineEmits(['scooter-select']);

const scooters = ref([]);
const loading = ref(true);
const error = ref(null);
let map = null;
let markers = []; // Храним ссылки на маркеры, чтобы удалять их при обновлении

// Инициализация карты
const initMap = () => {
  // Координаты центра Москвы
  map = L.map('map').setView([55.751244, 37.618423], 14);

  // Добавляем слой карты (используем бесплатный OpenStreetMap)
  L.tileLayer('https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png', {
    attribution: '&copy; OpenStreetMap contributors'
  }).addTo(map);
};

// Функция отрисовки маркеров
const renderMarkers = () => {
  // Очищаем старые маркеры
  markers.forEach(marker => map.removeLayer(marker));
  markers = [];

  scooters.value.forEach(scooter => {
    // Определяем цвет класса
    let colorClass = 'bg-red-500';
    if (scooter.current_charge >= 70) colorClass = 'bg-green-500';
    else if (scooter.current_charge >= 40) colorClass = 'bg-yellow-500';

    // Проверяем, выбран ли этот самокат
    const isSelected = props.selectedScooterId === scooter.id;
    const ringClass = isSelected ? 'ring-4 ring-indigo-500 scale-110' : '';

    // Создаем кастомную HTML иконку (как в вашей старой верстке)
    const customIcon = L.divIcon({
      className: 'custom-div-icon', // Класс-пустышка, чтобы убрать стандартные стили Leaflet
      html: `
        <div class="relative cursor-pointer transition-transform" style="transform: translate(-50%, -50%)">
           <div class="${colorClass} ${ringClass} w-10 h-10 rounded-full flex items-center justify-center text-white font-bold shadow-lg border-2 border-white">
             ${Math.floor(scooter.rating.overall)}★
           </div>
        </div>
      `,
      iconSize: [40, 40],
      iconAnchor: [20, 20] // Центрируем иконку
    });

    // Создаем маркер
    const marker = L.marker([scooter.latitude, scooter.longitude], { icon: customIcon })
      .addTo(map)
      .on('click', () => {
        selectScooter(scooter);
      });
    
    markers.push(marker);
  });
};

onMounted(async () => {
  initMap();
  await fetchScooters();
});

// Следим за изменением выбранного самоката, чтобы перерисовать "кольцо" выделения
watch(() => props.selectedScooterId, () => {
  if (scooters.value.length > 0) {
    renderMarkers();
  }
});

const fetchScooters = async () => {
  loading.value = true;
  error.value = null;

  try {
    const latitude = 55.751244;
    const longitude = 37.618423;
    // В реальном проекте используем apiService
    // const data = await apiService.getScootersNearby(latitude, longitude);
    
    // Имитация задержки API
    await new Promise(resolve => setTimeout(resolve, 800));

    // MOCK DATA (с реальными координатами Москвы)
    scooters.value = [
      {
        id: 'scooter-1',
        name: 'Xiaomi Pro 2',
        latitude: 55.751244,
        longitude: 37.618423,
        current_charge: 85,
        rating: { overall: 3.7, tags: [] }
      },
      {
        id: 'scooter-2',
        name: 'Ninebot Max',
        latitude: 55.755221,
        longitude: 37.617432,
        current_charge: 45,
        rating: { overall: 4.2, tags: [] }
      },
      {
        id: 'scooter-3',
        name: 'Segway ES2',
        latitude: 55.753256,
        longitude: 37.621487,
        current_charge: 20,
        rating: { overall: 2.5, tags: [] }
      },
      {
        id: 'scooter-4',
        name: 'Kaabo Mantis',
        latitude: 55.749123,
        longitude: 37.615221,
        current_charge: 92,
        rating: { overall: 4.8, tags: [] }
      }
    ];
    
    // После загрузки данных рисуем маркеры
    renderMarkers();

  } catch (err) {
    console.error('Error fetching scooters:', err);
    error.value = 'Ошибка загрузки данных';
  } finally {
    loading.value = false;
  }
};

const selectScooter = (scooter) => {
  emit('scooter-select', scooter);
  // Можно добавить центрирование карты на выбранном самокате
  map.setView([scooter.latitude, scooter.longitude], 16, { animate: true });
};
</script>

<style>
/* Важно: Leaflet создает свои контейнеры, нам нужно сбросить некоторые стили для кастомных иконок */
.leaflet-div-icon {
  background: transparent !important;
  border: none !important;
}
</style>