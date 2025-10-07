<template>
  <header class="dashboard-header">
    <div class="container">
      <div class="header-content">
        <div class="header-brand">
          <span class="header-icon">📊</span>
          <h1 class="header-title">Payment Dashboard</h1>
        </div>
        <div class="header-user">
          <div class="user-info">
            <span class="user-role">{{ capitalize(userRole || '') }}</span>
            <span class="user-email">{{ userEmail }}</span>
          </div>
          <button @click="$emit('logout')" class="btn btn--secondary">
            <span>🚪</span>
            Logout
          </button>
        </div>
      </div>
    </div>
  </header>
</template>

<script setup lang="ts">
import { capitalize } from '@/utils/formatters';

interface Props {
  userRole?: string;
  userEmail?: string;
}

defineProps<Props>();

defineEmits<{
  logout: [];
}>();
</script>

<style lang="scss" scoped>
.dashboard-header {
  background-color: var(--color-white);
  border-bottom: 1px solid var(--color-gray-200);
  box-shadow: var(--shadow-sm);

  .header-content {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: var(--spacing-4) 0;
  }

  .header-brand {
    display: flex;
    align-items: center;
    gap: var(--spacing-3);

    .header-icon {
      font-size: var(--font-size-2xl);
    }

    .header-title {
      color: var(--color-gray-900);
      margin: 0;
    }
  }

  .header-user {
    display: flex;
    align-items: center;
    gap: var(--spacing-4);

    .user-info {
      display: flex;
      flex-direction: column;
      align-items: flex-end;
      gap: var(--spacing-1);

      .user-role {
        background-color: var(--color-primary-light);
        color: var(--color-primary);
        padding: var(--spacing-1) var(--spacing-2);
        border-radius: var(--radius-xl);
        font-size: var(--font-size-xs);
        font-weight: 600;
      }

      .user-email {
        color: var(--color-gray-600);
        font-size: var(--font-size-sm);
      }
    }
  }
}

/* Responsive Design */
@media (max-width: 768px) {
  .dashboard-header .header-content {
    flex-direction: column;
    gap: var(--spacing-4);
    text-align: center;
  }
}
</style>