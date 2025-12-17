<template>
  <div class="bg-white rounded-xl shadow-lg p-6">
    <div class="mb-6">
      <h3 class="text-xl font-bold text-gray-800 mb-2">{{ scooter.name }}</h3>
      <p class="text-gray-600">Как вы оцениваете этот самокат?</p>
    </div>

    <form @submit.prevent="submitRating" class="space-y-8">
      <!-- Rating Criteria -->
      <div v-for="(criterion, key) in ratingCriteria" :key="key" class="pb-6 border-b border-gray-100">
        <div class="mb-3">
          <h4 class="font-semibold text-lg text-gray-800">{{ criterion.title }}</h4>
          <p class="text-sm text-gray-600">{{ criterion.description }}</p>
        </div>

        <div class="flex items-center">
          <div class="flex items-center" @mouseleave="hoverRatings[key] = null">
            <div 
              v-for="n in 5" 
              :key="n"
              class="cursor-pointer"
              @mouseover="hoverRatings[key] = n"
              @click="ratings[key] = n"
            >
              <svg 
                :class="[
                  'w-8 h-8',
                  n <= (hoverRatings[key] || ratings[key]) ? 'text-yellow-400' : 'text-gray-300',
                  'cursor-pointer hover:text-yellow-500'
                ]"
                fill="currentColor" 
                viewBox="0 0 20 20"
              >
                <path d="M9.049 2.927c.3-.921 1.603-.921 1.902 0l1.07 3.292a1 1 0 00.95.69h3.462c.969 0 1.371 1.24.588 1.81l-2.8 2.034a1 1 0 00-.364 1.118l1.07 3.292c.3.921-.755 1.688-1.54 1.118l-2.8-2.034a1 1 0 00-1.175 0l-2.8 2.034c-.784.57-1.838-.197-1.539-1.118l1.07-3.292a1 1 0 00-.364-1.118L2.98 8.72c-.783-.57-.38-1.81.588-1.81h3.461a1 1 0 00.951-.69l1.07-3.292z" />
              </svg>
            </div>
            <span class="ml-3 text-gray-700 font-medium">{{ ratings[key] }}★</span>
          </div>
        </div>
        <div class="mt-2 text-sm text-gray-500">
          {{ getRatingDescription(key, ratings[key]) }}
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
          :disabled="isSubmitting || !isFormValid"
          class="px-6 py-3 bg-indigo-600 hover:bg-indigo-700 text-white font-bold rounded-lg transition-colors disabled:opacity-50"
        >
          {{ isSubmitting ? 'Отправка...' : 'Отправить оценку' }}
        </button>
      </div>
    </form>
  </div>
</template>

<script setup>
import { ref, reactive, computed } from 'vue';

const props = defineProps({
  scooter: {
    type: Object,
    required: true
  }
});

const emit = defineEmits(['rating-submit', 'rating-cancel']);

// Rating criteria definitions
const ratingCriteria = {
  clean: {
    title: 'Чистота',
    description: 'Насколько чистый самокат?',
    key: 'clean'
  },
  control: {
    title: 'Управляемость',
    description: 'Насколько легко управлять самокатом?',
    key: 'control'
  },
  speed: {
    title: 'Скорость',
    description: 'Насколько хороша максимальная скорость?',
    key: 'speed'
  },
  brakes: {
    title: 'Тормоза',
    description: 'Насколько эффективны тормоза?',
    key: 'brakes'
  }
};

// Reactive data
const ratings = reactive({
  clean: 0,
  control: 0,
  speed: 0,
  brakes: 0
});

const hoverRatings = reactive({
  clean: null,
  control: null,
  speed: null,
  brakes: null
});

const comments = ref('');
const selectedImage = ref(null);
const isSubmitting = ref(false);
const fileInput = ref(null);

// Check if form is valid (all ratings must be > 0)
const isFormValid = computed(() => {
  return ratings.clean > 0 && 
         ratings.control > 0 && 
         ratings.speed > 0 && 
         ratings.brakes > 0;
});

// Get rating description based on value
const getRatingDescription = (criterion, value) => {
  const descriptions = {
    clean: [
      '',
      'Сильные загрязнения, липкие пятна, мусор',
      'Есть заметные загрязнения',
      'Умеренные загрязнения',
      'В целом чистый',
      'Полностью чистый'
    ],
    control: [
      '',
      'Руль люфтит, самокат «ведёт»',
      'Требует постоянного внимания',
      'Умеренные проблемы с управлением',
      'Хорошее управление',
      'Плавное вращение, стабильное движение'
    ],
    speed: [
      '',
      'Едва разгоняется',
      'Медленнее обычного',
      'Средняя скорость',
      'Хорошая скорость',
      'Максимальная скорость, соответствует заявленной'
    ],
    brakes: [
      '',
      'Не срабатывают, долгий тормозной путь',
      'Слабая реакция тормозов',
      'Умеренная эффективность тормозов',
      'Хорошая эффективность тормозов',
      'Мгновенный отклик, плавное торможение'
    ]
  };

  return descriptions[criterion][value] || '';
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
  fileInput.value.value = '';
};

// Submit the rating
const submitRating = async () => {
  if (!isFormValid.value) {
    alert('Пожалуйста, оцените все критерии');
    return;
  }

  isSubmitting.value = true;

  try {
    // Данные для отправки (в будущем это будет отправляться в Rating Service)
    const ratingData = {
      scooter_id: props.scooter.id,
      user_id: localStorage.getItem('userId'),
      categories: [
        { key: 'clean', name: 'Чистота', stars: ratings.clean },
        { key: 'control', name: 'Управляемость', stars: ratings.control },
        { key: 'speed', name: 'Скорость', stars: ratings.speed },
        { key: 'brakes', name: 'Тормоза', stars: ratings.brakes }
      ],
      comments: comments.value,
      timestamp: new Date().toISOString()
    };

    console.log('Rating data to submit:', ratingData);
    
    // TODO: Когда Rating Service будет готов, отправить данные туда
    // await apiService.submitRating(ratingData);

    // Emit success event
    emit('rating-submit', ratingData);
  } catch (error) {
    console.error('Error submitting rating:', error);
    alert('Ошибка отправки оценки: ' + error.message);
  } finally {
    isSubmitting.value = false;
  }
};
</script>