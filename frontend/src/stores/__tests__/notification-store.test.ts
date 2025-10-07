import { describe, it, expect, vi, beforeEach, afterEach } from "vitest";
import { setActivePinia, createPinia } from "pinia";
import { useNotificationStore } from "../notification-store";

describe("Notification Store", () => {
  beforeEach(() => {
    setActivePinia(createPinia());
    vi.useFakeTimers();
  });

  afterEach(() => {
    vi.useRealTimers();
  });

  describe("initial state", () => {
    it("should have correct initial state", () => {
      const store = useNotificationStore();

      expect(store.notifications).toEqual([]);
    });
  });

  describe("addNotification", () => {
    it("should add notification with generated ID", () => {
      const store = useNotificationStore();

      const notification = {
        type: "success" as const,
        message: "Test message",
        duration: 3000,
      };

      store.addNotification(notification);

      expect(store.notifications).toHaveLength(1);
      expect(store.notifications[0]).toMatchObject({
        ...notification,
        duration: 3000,
      });
      expect(store.notifications[0].id).toBeDefined();
    });

    it("should use default duration when not provided", () => {
      const store = useNotificationStore();

      store.addNotification({
        type: "info",
        message: "Test message",
      });

      expect(store.notifications[0].duration).toBe(5000);
    });

    it("should use custom duration when provided", () => {
      const store = useNotificationStore();

      store.addNotification({
        type: "warning",
        message: "Test message",
        duration: 8000,
      });

      expect(store.notifications[0].duration).toBe(8000);
    });

    it("should auto-remove notification after duration", () => {
      const store = useNotificationStore();

      store.addNotification({
        type: "success",
        message: "Test message",
        duration: 1000,
      });

      expect(store.notifications).toHaveLength(1);

      vi.advanceTimersByTime(1000);

      expect(store.notifications).toHaveLength(0);
    });

    it("should treat duration 0 as falsy and use default duration", () => {
      const store = useNotificationStore();

      store.addNotification({
        type: "error",
        message: "Test message with duration 0",
        duration: 0,
      });

      expect(store.notifications).toHaveLength(1);

      const notification = store.notifications[0];
      expect(notification.duration).toBe(5000);
      expect(notification.message).toBe("Test message with duration 0");

      vi.advanceTimersByTime(5000);
      expect(store.notifications).toHaveLength(0);
    });

    it("should not auto-remove if duration is negative", () => {
      const store = useNotificationStore();

      store.addNotification({
        type: "error",
        message: "Persistent message",
        duration: -1,
      });

      expect(store.notifications).toHaveLength(1);

      const notification = store.notifications[0];
      expect(notification.duration).toBe(-1);

      vi.advanceTimersByTime(10000);
      expect(store.notifications).toHaveLength(1);
    });

    it("should generate unique IDs", () => {
      const store = useNotificationStore();

      store.addNotification({
        type: "success",
        message: "Message 1",
      });

      store.addNotification({
        type: "success",
        message: "Message 2",
      });

      expect(store.notifications).toHaveLength(2);
      expect(store.notifications[0].id).not.toBe(store.notifications[1].id);
    });
  });

  describe("convenience methods", () => {
    it("should add success notification", () => {
      const store = useNotificationStore();

      store.showSuccess("Success message");

      expect(store.notifications).toHaveLength(1);
      expect(store.notifications[0]).toMatchObject({
        type: "success",
        message: "Success message",
        duration: 5000,
      });
    });

    it("should add success notification with custom duration", () => {
      const store = useNotificationStore();

      store.showSuccess("Success message", 3000);

      expect(store.notifications[0].duration).toBe(3000);
    });

    it("should add error notification", () => {
      const store = useNotificationStore();

      store.showError("Error message");

      expect(store.notifications).toHaveLength(1);
      expect(store.notifications[0]).toMatchObject({
        type: "error",
        message: "Error message",
        duration: 5000,
      });
    });

    it("should add error notification with custom duration", () => {
      const store = useNotificationStore();

      store.showError("Error message", 8000);

      expect(store.notifications[0].duration).toBe(8000);
    });

    it("should add info notification", () => {
      const store = useNotificationStore();

      store.showInfo("Info message");

      expect(store.notifications).toHaveLength(1);
      expect(store.notifications[0]).toMatchObject({
        type: "info",
        message: "Info message",
        duration: 5000,
      });
    });

    it("should add info notification with custom duration", () => {
      const store = useNotificationStore();

      store.showInfo("Info message", 2000);

      expect(store.notifications[0].duration).toBe(2000);
    });

    it("should add warning notification", () => {
      const store = useNotificationStore();

      store.showWarning("Warning message");

      expect(store.notifications).toHaveLength(1);
      expect(store.notifications[0]).toMatchObject({
        type: "warning",
        message: "Warning message",
        duration: 5000,
      });
    });

    it("should add warning notification with custom duration", () => {
      const store = useNotificationStore();

      store.showWarning("Warning message", 6000);

      expect(store.notifications[0].duration).toBe(6000);
    });
  });

  describe("removeNotification", () => {
    it("should remove notification by ID", () => {
      const store = useNotificationStore();

      store.showSuccess("Message 1");
      store.showSuccess("Message 2");

      const idToRemove = store.notifications[0].id;

      expect(store.notifications).toHaveLength(2);

      store.removeNotification(idToRemove);

      expect(store.notifications).toHaveLength(1);
      expect(store.notifications[0].message).toBe("Message 2");
    });

    it("should handle removing non-existent notification", () => {
      const store = useNotificationStore();

      store.showSuccess("Test message");
      expect(store.notifications).toHaveLength(1);

      store.removeNotification("non-existent-id");
      expect(store.notifications).toHaveLength(1);
    });

    it("should handle removing notification when array is empty", () => {
      const store = useNotificationStore();

      expect(store.notifications).toHaveLength(0);

      store.removeNotification("non-existent-id");
      expect(store.notifications).toHaveLength(0);
    });
  });

  describe("clearAll", () => {
    it("should clear all notifications", () => {
      const store = useNotificationStore();

      store.showSuccess("Message 1");
      store.showError("Message 2");
      store.showInfo("Message 3");

      expect(store.notifications).toHaveLength(3);

      store.clearAll();

      expect(store.notifications).toHaveLength(0);
    });

    it("should handle clearing when array is already empty", () => {
      const store = useNotificationStore();

      expect(store.notifications).toHaveLength(0);

      store.clearAll();
      expect(store.notifications).toHaveLength(0);
    });
  });

  describe("timer management", () => {
    it("should handle multiple timers correctly", () => {
      const store = useNotificationStore();

      store.addNotification({
        type: "success",
        message: "Message 1",
        duration: 1000,
      });

      store.addNotification({
        type: "success",
        message: "Message 2",
        duration: 2000,
      });

      store.addNotification({
        type: "success",
        message: "Message 3",
        duration: 3000,
      });

      expect(store.notifications).toHaveLength(3);

      vi.advanceTimersByTime(1000);
      expect(store.notifications).toHaveLength(2);
      expect(
        store.notifications.find((n: any) => n.message === "Message 1")
      ).toBeUndefined();

      vi.advanceTimersByTime(1000);
      expect(store.notifications).toHaveLength(1);
      expect(
        store.notifications.find((n: any) => n.message === "Message 2")
      ).toBeUndefined();

      vi.advanceTimersByTime(1000);
      expect(store.notifications).toHaveLength(0);
    });

    it("should handle timer cleanup when notification is manually removed", () => {
      const store = useNotificationStore();

      store.addNotification({
        type: "success",
        message: "Test message",
        duration: 5000,
      });

      const notificationId = store.notifications[0].id;
      store.removeNotification(notificationId);

      expect(store.notifications).toHaveLength(0);

      vi.advanceTimersByTime(6000);

      expect(store.notifications).toHaveLength(0);
    });
  });

  describe("readonly state", () => {
    it("should expose notifications as readonly", () => {
      const store = useNotificationStore();

      store.showSuccess("Test message");

      expect(store.notifications).toHaveLength(1);

      const originalLength = store.notifications.length;
      try {
        store.notifications = [];
      } catch (error) {}
      expect(store.notifications).toHaveLength(originalLength);
    });
  });
});
