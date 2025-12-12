<template>
  <div class="flex items-center" @mouseleave="hoverRating = null">
    <div 
      v-for="n in maxStars" 
      :key="n"
      class="cursor-pointer"
      @mouseover="!readonly ? hoverRating = n : null"
      @click="!readonly ? setRating(n) : null"
    >
      <svg 
        :class="[
          'w-6 h-6',
          n <= currentRating ? 'text-yellow-400' : 'text-gray-300',
          !readonly ? 'cursor-pointer hover:text-yellow-500' : 'cursor-default'
        ]"
        fill="currentColor" 
        viewBox="0 0 20 20"
      >
        <path d="M9.049 2.927c.3-.921 1.603-.921 1.902 0l1.07 3.292a1 1 0 00.95.69h3.462c.969 0 1.371 1.24.588 1.81l-2.8 2.034a1 1 0 00-.364 1.118l1.07 3.292c.3.921-.755 1.688-1.54 1.118l-2.8-2.034a1 1 0 00-1.175 0l-2.8 2.034c-.784.57-1.838-.197-1.539-1.118l1.07-3.292a1 1 0 00-.364-1.118L2.98 8.72c-.783-.57-.38-1.81.588-1.81h3.461a1 1 0 00.951-.69l1.07-3.292z" />
      </svg>
    </div>
    <span v-if="showValue" class="ml-2 text-gray-700">{{ currentRating }}{{ unit }}</span>
  </div>
</template>

<script setup>
import { ref, computed } from 'vue';

// Define props
const props = defineProps({
  modelValue: {
    type: Number,
    default: 0
  },
  maxStars: {
    type: Number,
    default: 5
  },
  readonly: {
    type: Boolean,
    default: false
  },
  showValue: {
    type: Boolean,
    default: false
  },
  unit: {
    type: String,
    default: '★'
  }
});

// Define emits
const emit = defineEmits(['update:modelValue']);

// Reactive variables
const hoverRating = ref(null);

// Computed property for current rating
const currentRating = computed(() => {
  return hoverRating.value || props.modelValue;
});

// Function to set rating
const setRating = (rating) => {
  if (!props.readonly) {
    emit('update:modelValue', rating);
  }
};
</script>