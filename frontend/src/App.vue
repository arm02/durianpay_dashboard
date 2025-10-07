<template>
  <div id="app">
    <!-- Main Router View -->
    <router-view />
    
    <!-- Global Notification Component -->
    <NotificationComponent />
  </div>
</template>

<script setup lang="ts">
import { onMounted } from 'vue';
import { useAuthStore } from '@/stores/auth-store';
import NotificationComponent from '@/components/NotificationComponent.vue';

// Initialize authentication state from localStorage
const authStore = useAuthStore();

onMounted(() => {
  authStore.loadFromStorage();
});
</script>

<style>
/* Global app styles are loaded from main.css */
#app {
  min-height: 100vh;
}
</style>