import { defineStore } from "pinia";
import { ref, computed, readonly } from "vue";
import type { User, AuthRequest } from "@/types";
import { authService } from "@/services/auth-service";
import { useNotificationStore } from "./notification-store";

export const useAuthStore = defineStore("auth", () => {
  // State
  const user = ref<User | null>(null);
  const token = ref<string | null>(null);
  const isLoading = ref(false);

  // Getters
  const isAuthenticated = computed(() => !!token.value && !!user.value);
  const userRole = computed(() => user.value?.role);

  // Actions
  const loadFromStorage = () => {
    const storedToken = authService.getStoredToken();
    const storedUser = authService.getCurrentUser();

    if (storedToken && storedUser) {
      token.value = storedToken;
      user.value = storedUser;
    }
  };

  const login = async (credentials: AuthRequest): Promise<void> => {
    const notificationStore = useNotificationStore();

    try {
      isLoading.value = true;

      const response = await authService.login(credentials);
      
      token.value = response.token;
      user.value = {
        id: "",
        email: credentials.email,
        role: response.role,
      };

      notificationStore.showSuccess("Login successful!");
    } catch (error: any) {
      const errorMessage = error.message || "Login failed";
      notificationStore.showError(errorMessage);
      throw error;
    } finally {
      isLoading.value = false;
    }
  };

  const logout = (): void => {
    const notificationStore = useNotificationStore();

    authService.logout();
    user.value = null;
    token.value = null;

    notificationStore.showInfo("Logged out successfully");
  };

  const canReviewPayments = computed((): boolean => {
    return user.value?.role === "operation";
  });

  // Initialize store
  loadFromStorage();

  return {
    user: readonly(user),
    token: readonly(token),
    isLoading: readonly(isLoading),
    isAuthenticated,
    userRole,
    canReviewPayments,
    login,
    logout,
    loadFromStorage,
  };
});
