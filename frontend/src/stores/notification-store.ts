import { defineStore } from "pinia";
import { ref, readonly } from "vue";
import type { NotificationMessage } from "@/types";

export const useNotificationStore = defineStore("notification", () => {
  // State
  const notifications = ref<NotificationMessage[]>([]);

  // Actions
  const addNotification = (
    notification: Omit<NotificationMessage, "id">
  ): void => {
    const id = Date.now().toString() + Math.random().toString(36).substr(2, 9);
    const newNotification: NotificationMessage = {
      ...notification,
      id,
      duration: notification.duration || 5000,
    };

    notifications.value.push(newNotification);

    // Auto remove after duration
    if (newNotification.duration && newNotification.duration > 0) {
      setTimeout(() => {
        removeNotification(id);
      }, newNotification.duration);
    }
  };

  const removeNotification = (id: string): void => {
    const index = notifications.value.findIndex((n) => n.id === id);
    if (index > -1) {
      notifications.value.splice(index, 1);
    }
  };

  const clearAll = (): void => {
    notifications.value = [];
  };

  // Convenience methods
  const showSuccess = (message: string, duration?: number): void => {
    addNotification({ type: "success", message, duration });
  };

  const showError = (message: string, duration?: number): void => {
    addNotification({ type: "error", message, duration });
  };

  const showWarning = (message: string, duration?: number): void => {
    addNotification({ type: "warning", message, duration });
  };

  const showInfo = (message: string, duration?: number): void => {
    addNotification({ type: "info", message, duration });
  };

  return {
    notifications: readonly(notifications),
    addNotification,
    removeNotification,
    clearAll,
    showSuccess,
    showError,
    showWarning,
    showInfo,
  };
});
