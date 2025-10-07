<template>
  <teleport to="body">
    <div class="notification-container">
      <transition-group name="notification" tag="div">
        <div
          v-for="notification in notifications"
          :key="notification.id"
          :class="getNotificationClass(notification.type)"
          class="notification"
        >
          <div class="notification__content">
            <span class="notification__icon">{{ getNotificationIcon(notification.type) }}</span>
            <span class="notification__message">{{ notification.message }}</span>
            <button
              @click="removeNotification(notification.id)"
              class="notification__close"
              aria-label="Close notification"
            >
              ×
            </button>
          </div>
        </div>
      </transition-group>
    </div>
  </teleport>
</template>

<script setup lang="ts">
import { storeToRefs } from 'pinia';
import { useNotificationStore } from '@/stores/notification-store';
import type { NotificationMessage } from '@/types';

const notificationStore = useNotificationStore();
const { notifications } = storeToRefs(notificationStore);

const getNotificationClass = (type: NotificationMessage['type']): string => {
  return `notification--${type}`;
};

const getNotificationIcon = (type: NotificationMessage['type']): string => {
  const icons = {
    success: '✅',
    error: '❌',
    warning: '⚠️',
    info: 'ℹ️',
  };
  return icons[type];
};

const removeNotification = (id: string): void => {
  notificationStore.removeNotification(id);
};
</script>

<style lang="scss" scoped>
.notification-container {
  position: fixed;
  top: var(--spacing-4);
  right: var(--spacing-4);
  z-index: 1000;
  pointer-events: none;

  .notification {
    pointer-events: all;
    margin-bottom: var(--spacing-2);

    &__content {
      display: flex;
      align-items: center;
      gap: var(--spacing-3);
    }

    &__icon {
      flex-shrink: 0;
      font-size: var(--font-size-lg);
    }

    &__message {
      flex: 1;
      font-weight: 500;
    }

    &__close {
      background: none;
      border: none;
      font-size: var(--font-size-xl);
      cursor: pointer;
      padding: 0;
      width: 24px;
      height: 24px;
      display: flex;
      align-items: center;
      justify-content: center;
      border-radius: 50%;
      transition: background-color var(--transition-fast);

      &:hover {
        background-color: rgba(0, 0, 0, 0.1);
      }
    }

    &-enter-active,
    &-leave-active {
      transition: all 0.3s ease;
    }

    &-enter-from {
      transform: translateX(100%);
      opacity: 0;
    }

    &-leave-to {
      transform: translateX(100%);
      opacity: 0;
    }

    &-move {
      transition: transform 0.3s ease;
    }
  }
}
</style>