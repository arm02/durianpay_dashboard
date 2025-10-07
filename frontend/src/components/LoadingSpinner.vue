<template>
  <div :class="containerClass">
    <div class="spinner" :style="spinnerStyle"></div>
    <span v-if="message" class="loading-message">{{ message }}</span>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue';

interface Props {
  size?: 'small' | 'medium' | 'large';
  message?: string;
  center?: boolean;
}

const props = withDefaults(defineProps<Props>(), {
  size: 'medium',
  center: false,
});

const containerClass = computed(() => {
  return [
    'loading-container',
    props.center && 'loading-container--center',
  ].filter(Boolean);
});

const spinnerStyle = computed(() => {
  const sizes = {
    small: '16px',
    medium: '24px',
    large: '32px',
  };
  
  const size = sizes[props.size];
  return {
    width: size,
    height: size,
  };
});
</script>

<style lang="scss" scoped>
.loading-container {
  display: flex;
  align-items: center;
  gap: var(--spacing-3);

  &--center {
    justify-content: center;
    padding: var(--spacing-8);
  }

  .loading-message {
    color: var(--color-gray-600);
    font-size: var(--font-size-sm);
  }
}
</style>