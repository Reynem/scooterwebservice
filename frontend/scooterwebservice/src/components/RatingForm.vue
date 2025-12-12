<template>
  <div class="bg-white rounded-xl shadow-lg p-6">
    <div class="mb-6">
      <h3 class="text-xl font-bold text-gray-800 mb-2">{{ scooter.name }}</h3>
      <p class="text-gray-600">Как вы оцениваете этот самокат?</p>
    </div>

    <!-- Rating Criteria -->
    <form @submit.prevent="submitRating" class="space-y-8">
      <div v-for="(criterion, key) in ratingCriteria" :key="key" class="pb-6 border-b border-gray-100">
        <div class="mb-3">
          <h4 class="font-semibold text-lg text-gray-800">{{ criterion.title }}</h4>
          <p class="text-sm text-gray-600">{{ criterion.description }}</p>
        </div>

        <div class="flex items-center">
          <StarRating
            v-model="ratings[key]"
            :max-stars="5"
            :show-value="true"
            class="mr-4"
          />
          <div class="text-sm text-gray-500">
            {{ getRatingDescription(key, ratings[key]) }}
          </div>
        </div>
      </div>

      <!-- Additional Comments -->
      <div class="pb-6 border-b border-gray-100">
        <label class="block text-gray-700 text-sm font-bold mb-2" for="comments">
          Дополнительные комментарии
        </label>
        <textarea
          id="comments"
          v-model="comments"
          class="shadow appearance-none border rounded w-full py-2 px-3 text-gray-700 leading-tight focus:outline-none focus:shadow-outline"
          rows="4"
          placeholder="Поделитесь дополнительной информацией о самокате..."
        ></textarea>
      </div>

      <!-- Photo Upload -->
      <div class="pb-6 border-b border-gray-100">
        <label class="block text-gray-700 text-sm font-bold mb-2">
          Фото (необязательно)
        </label>
        <div class="flex items-center">
          <input
            type="file"
            accept="image/*"
            @change="onFileChange"
            class="hidden"
            ref="fileInput"
          />
          <button
            type="button"
            @click="$refs.fileInput.click()"
            class="bg-gray-200 hover:bg-gray-300 text-gray-800 font-medium py-2 px-4 rounded-lg transition-colors"
          >
            Выбрать фото
          </button>
          <div v-if="selectedImage" class="ml-4 flex items-center">
            <img :src="selectedImage" alt="Selected" class="h-16 w-16 object-cover rounded border" />
            <button
              type="button"
              @click="removeImage"
              class="ml-2 text-red-500 hover:text-red-700"
            >
              Удалить
            </button>
          </div>
        </div>
      </div>

      <!-- Submit Button -->
      <div class="flex justify-end space-x-4 pt-4">
        <button
          type="button"
          @click="$emit('rating-cancel')"
          class="px-6 py-3 border border-gray-300 rounded-lg text-gray-700 hover:bg-gray-100 transition-colors"
          :disabled="isSubmitting"
        >
          Отмена
        </button>
        <button
          type="submit"
          :disabled="isSubmitting"
          class="px-6 py-3 bg-indigo-600 hover:bg-indigo-700 text-white font-bold rounded-lg transition-colors disabled:opacity-50"
        >
          {{ isSubmitting ? 'Отправка...' : 'Отправить оценку' }}
        </button>
      </div>
    </form>
  </div>
</template>

<script setup>
import { ref, reactive } from 'vue';
import StarRating from './StarRating.vue';
import { apiService } from '../services/api';

// Define props
const props = defineProps({
  scooter: {
    type: Object,
    required: true
  }
});

// Define emits
const emit = defineEmits(['rating-submit', 'rating-cancel']);

// Rating criteria definitions
const ratingCriteria = {
  clean: {
    title: 'Чистота',
    description: 'Насколько чистый самокат?'
  },
  control: {
    title: 'Управляемость',
    description: 'Насколько легко управлять самокатом?'
  },
  speed: {
    title: 'Скорость',
    description: 'Насколько хороша максимальная скорость?'
  },
  brakes: {
    title: 'Тормоза',
    description: 'Насколько эффективны тормоза?'
  }
};

// Reactive data
const ratings = reactive({
  clean: 0,
  control: 0,
  speed: 0,
  brakes: 0
});

const comments = ref('');
const selectedImage = ref(null);
const isSubmitting = ref(false);
const fileInput = ref(null);

// Get rating description based on value
const getRatingDescription = (criterion, value) => {
  const descriptions = {
    clean: [
      'Сильные загрязнения, липкие пятна, мусор',
      'Есть заметные загрязнения',
      'Умеренные загрязнения',
      'В целом чистый',
      'Очень чистый',
      'Полностью чистый'
    ],
    control: [
      'Руль люфтит, самокат «ведёт»',
      'Требует постоянного внимания',
      'Умеренные проблемы с управлением',
      'Хорошее управление',
      'Отличное управление',
      'Плавное вращение, стабильное движение'
    ],
    speed: [
      'Едва разгоняется',
      'Медленнее обычного',
      'Средняя скорость',
      'Близко к нормальной скорости',
      'Хорошая скорость',
      'Максимальная скорость, соответствует заявленной'
    ],
    brakes: [
      'Не срабатывают, долгий тормозной путь',
      'Слабая реакция тормозов',
      'Умеренная эффективность тормозов',
      'Хорошая эффективность тормозов',
      'Быстрая реакция',
      'Мгновенный отклик, плавное торможение'
    ]
  };

  // Value comes from 0-5 scale, but descriptions are 0-indexed
  return descriptions[criterion][Math.min(value, 5)] || '';
};

// Handle file selection
const onFileChange = (event) => {
  const file = event.target.files[0];
  if (file) {
    const reader = new FileReader();
    reader.onload = (e) => {
      selectedImage.value = e.target.result;
    };
    reader.readAsDataURL(file);
  }
};

// Remove selected image
const removeImage = () => {
  selectedImage.value = null;
  fileInput.value.value = ''; // Reset file input
};

// Submit the rating
const submitRating = async () => {
  isSubmitting.value = true;

  try {
    // Prepare rating data
    const ratingData = {
      scooter_id: props.scooter.id,
      ratings: {
        clean: ratings.clean,
        control: ratings.control,
        speed: ratings.speed,
        brakes: ratings.brakes
      },
      comments: comments.value
      // Note: In a real app, image would be uploaded separately
    };

    // Call API to submit rating
    const result = await apiService.submitRating(ratingData);
    console.log('Rating submitted successfully:', result);

    // Emit success event
    emit('rating-submit', result);
  } catch (error) {
    console.error('Error submitting rating:', error);
    alert('Ошибка отправки оценки: ' + error.message);
  } finally {
    isSubmitting.value = false;
  }
};
</script>