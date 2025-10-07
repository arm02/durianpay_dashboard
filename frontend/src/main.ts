import { createApp } from 'vue';
import { createPinia } from 'pinia';
import router from './router';
import App from './App.vue';

// Global Styles
import '@/styles/main.css';

// Create Vue Application
const app = createApp(App);

// Install Plugins
app.use(createPinia());
app.use(router);

// Mount Application
app.mount('#app');