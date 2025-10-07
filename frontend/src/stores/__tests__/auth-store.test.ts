import { describe, it, expect, vi, beforeEach } from "vitest";
import { setActivePinia, createPinia } from "pinia";
import { useAuthStore } from "../auth-store";
import { authService } from "../../services/auth-service";
import { useNotificationStore } from "../notification-store";
import type { AuthRequest } from "../../types";

vi.mock("../../services/auth-service", () => ({
  authService: {
    login: vi.fn(),
    logout: vi.fn(),
    getStoredToken: vi.fn(),
    getCurrentUser: vi.fn(),
  },
}));

vi.mock("../notification-store", () => ({
  useNotificationStore: vi.fn(() => ({
    showSuccess: vi.fn(),
    showError: vi.fn(),
    showInfo: vi.fn(),
  })),
}));

describe("Auth Store", () => {
  beforeEach(() => {
    setActivePinia(createPinia());
    vi.clearAllMocks();
  });

  describe("initial state", () => {
    it("should have correct initial state when no stored auth data", () => {
      vi.mocked(authService.getStoredToken).mockReturnValue(null);
      vi.mocked(authService.getCurrentUser).mockReturnValue(null);

      const store = useAuthStore();

      expect(store.user).toBeNull();
      expect(store.token).toBeNull();
      expect(store.isLoading).toBe(false);
      expect(store.isAuthenticated).toBe(false);
    });

    it("should load auth data from storage on initialization", () => {
      const mockToken = "stored-token";
      const mockUser = {
        id: "1",
        email: "test@example.com",
        role: "cs" as const,
      };

      vi.mocked(authService.getStoredToken).mockReturnValue(mockToken);
      vi.mocked(authService.getCurrentUser).mockReturnValue(mockUser);

      const store = useAuthStore();

      expect(store.token).toBe(mockToken);
      expect(store.user).toEqual(mockUser);
      expect(store.isAuthenticated).toBe(true);
    });

    it("should not load partial auth data", () => {
      vi.mocked(authService.getStoredToken).mockReturnValue("token");
      vi.mocked(authService.getCurrentUser).mockReturnValue(null);

      const store = useAuthStore();

      expect(store.token).toBeNull();
      expect(store.user).toBeNull();
      expect(store.isAuthenticated).toBe(false);
    });
  });

  describe("getters", () => {
    it("should compute isAuthenticated correctly", () => {
      vi.mocked(authService.getStoredToken).mockReturnValue(null);
      vi.mocked(authService.getCurrentUser).mockReturnValue(null);

      const store = useAuthStore();

      expect(store.isAuthenticated).toBe(false);
    });

    it("should compute userRole correctly", () => {
      const mockUser = {
        id: "1",
        email: "test@example.com",
        role: "operation" as const,
      };
      vi.mocked(authService.getStoredToken).mockReturnValue("token");
      vi.mocked(authService.getCurrentUser).mockReturnValue(mockUser);

      const store = useAuthStore();

      expect(store.userRole).toBe("operation");
    });

    it("should compute canReviewPayments correctly for CS user", () => {
      const mockUser = {
        id: "1",
        email: "cs@example.com",
        role: "cs" as const,
      };
      vi.mocked(authService.getStoredToken).mockReturnValue("token");
      vi.mocked(authService.getCurrentUser).mockReturnValue(mockUser);

      const store = useAuthStore();

      expect(store.canReviewPayments).toBe(false);
    });

    it("should compute canReviewPayments correctly for Operation user", () => {
      const mockUser = {
        id: "2",
        email: "op@example.com",
        role: "operation" as const,
      };
      vi.mocked(authService.getStoredToken).mockReturnValue("token");
      vi.mocked(authService.getCurrentUser).mockReturnValue(mockUser);

      const store = useAuthStore();

      expect(store.canReviewPayments).toBe(true);
    });
  });

  describe("actions", () => {
    describe("login", () => {
      it("should login successfully", async () => {
        vi.mocked(authService.getStoredToken).mockReturnValue(null);
        vi.mocked(authService.getCurrentUser).mockReturnValue(null);

        const mockResponse = {
          token: "new-token",
          role: "cs" as const,
        };

        vi.mocked(authService.login).mockResolvedValue(mockResponse);
        const mockNotificationStore: any = {
          showSuccess: vi.fn(),
          showError: vi.fn(),
          showInfo: vi.fn(),
        };
        vi.mocked(useNotificationStore).mockReturnValue(mockNotificationStore);

        const store = useAuthStore();
        const credentials: AuthRequest = {
          email: "test@example.com",
          password: "password123",
        };

        await store.login(credentials);

        expect(authService.login).toHaveBeenCalledWith(credentials);
        expect(mockNotificationStore.showSuccess).toHaveBeenCalledWith(
          "Login successful!"
        );
        expect(store.token).toBe(mockResponse.token);
        expect(store.user).toEqual({
          id: "",
          email: credentials.email,
          role: mockResponse.role,
        });
        expect(store.isLoading).toBe(false);
      });

      it("should handle login failure", async () => {
        vi.mocked(authService.getStoredToken).mockReturnValue(null);
        vi.mocked(authService.getCurrentUser).mockReturnValue(null);

        const mockError = new Error("Invalid credentials");
        vi.mocked(authService.login).mockRejectedValue(mockError);

        const mockNotificationStore: any = {
          showSuccess: vi.fn(),
          showError: vi.fn(),
          showInfo: vi.fn(),
        };
        vi.mocked(useNotificationStore).mockReturnValue(mockNotificationStore);

        const store = useAuthStore();
        const credentials: AuthRequest = {
          email: "test@example.com",
          password: "wrongpassword",
        };

        await expect(store.login(credentials)).rejects.toThrow(
          "Invalid credentials"
        );

        expect(mockNotificationStore.showError).toHaveBeenCalledWith(
          "Invalid credentials"
        );
        expect(store.token).toBeNull();
        expect(store.user).toBeNull();
        expect(store.isLoading).toBe(false);
      });

      it("should set loading state during login", async () => {
        vi.mocked(authService.getStoredToken).mockReturnValue(null);
        vi.mocked(authService.getCurrentUser).mockReturnValue(null);

        let resolveLogin: (value: any) => void;
        const loginPromise = new Promise((resolve) => {
          resolveLogin = resolve;
        });

        vi.mocked(authService.login).mockImplementation(() => loginPromise);
        const mockNotificationStore: any = {
          showSuccess: vi.fn(),
          showError: vi.fn(),
          showInfo: vi.fn(),
        };
        vi.mocked(useNotificationStore).mockReturnValue(mockNotificationStore);

        const store = useAuthStore();
        const credentials: AuthRequest = {
          email: "test@example.com",
          password: "password123",
        };

        const loginCall = store.login(credentials);

        expect(store.isLoading).toBe(true);

        resolveLogin!({
          token: "mock-token",
          role: "cs",
        });

        await loginCall;

        expect(store.isLoading).toBe(false);
      });

      it("should handle error without message", async () => {
        vi.mocked(authService.getStoredToken).mockReturnValue(null);
        vi.mocked(authService.getCurrentUser).mockReturnValue(null);

        const mockError = new Error();
        mockError.message = "";
        vi.mocked(authService.login).mockRejectedValue(mockError);

        const mockNotificationStore: any = {
          showSuccess: vi.fn(),
          showError: vi.fn(),
          showInfo: vi.fn(),
        };
        vi.mocked(useNotificationStore).mockReturnValue(mockNotificationStore);

        const store = useAuthStore();
        const credentials: AuthRequest = {
          email: "test@example.com",
          password: "wrongpassword",
        };

        await expect(store.login(credentials)).rejects.toThrow();

        expect(mockNotificationStore.showError).toHaveBeenCalledWith(
          "Login failed"
        );
      });
    });

    describe("logout", () => {
      it("should logout successfully", () => {
        const mockUser = {
          id: "1",
          email: "test@example.com",
          role: "cs" as const,
        };
        vi.mocked(authService.getStoredToken).mockReturnValue("token");
        vi.mocked(authService.getCurrentUser).mockReturnValue(mockUser);

        const mockNotificationStore: any = {
          showSuccess: vi.fn(),
          showError: vi.fn(),
          showInfo: vi.fn(),
        };
        vi.mocked(useNotificationStore).mockReturnValue(mockNotificationStore);

        const store = useAuthStore();

        expect(store.isAuthenticated).toBe(true);

        store.logout();

        expect(authService.logout).toHaveBeenCalled();
        expect(mockNotificationStore.showInfo).toHaveBeenCalledWith(
          "Logged out successfully"
        );
        expect(store.token).toBeNull();
        expect(store.user).toBeNull();
        expect(store.isAuthenticated).toBe(false);
      });
    });

    describe("loadFromStorage", () => {
      it("should load valid auth data", () => {
        const mockToken = "stored-token";
        const mockUser = {
          id: "1",
          email: "test@example.com",
          role: "operation" as const,
        };

        vi.mocked(authService.getStoredToken).mockReturnValue(mockToken);
        vi.mocked(authService.getCurrentUser).mockReturnValue(mockUser);

        const store = useAuthStore();

        expect(store.token).toBe(mockToken);
        expect(store.user).toEqual(mockUser);
        expect(store.isAuthenticated).toBe(true);
      });

      it("should not load when token is missing", () => {
        vi.mocked(authService.getStoredToken).mockReturnValue(null);
        vi.mocked(authService.getCurrentUser).mockReturnValue({
          id: "1",
          email: "test@example.com",
          role: "cs",
        });

        const store = useAuthStore();

        expect(store.token).toBeNull();
        expect(store.user).toBeNull();
        expect(store.isAuthenticated).toBe(false);
      });

      it("should not load when user is missing", () => {
        vi.mocked(authService.getStoredToken).mockReturnValue("token");
        vi.mocked(authService.getCurrentUser).mockReturnValue(null);

        const store = useAuthStore();

        expect(store.token).toBeNull();
        expect(store.user).toBeNull();
        expect(store.isAuthenticated).toBe(false);
      });
    });
  });

  describe("reactive updates", () => {
    it("should update isAuthenticated when token and user change", () => {
      vi.mocked(authService.getStoredToken).mockReturnValue(null);
      vi.mocked(authService.getCurrentUser).mockReturnValue(null);

      const mockNotificationStore: any = {
        showSuccess: vi.fn(),
        showError: vi.fn(),
        showInfo: vi.fn(),
      };
      vi.mocked(useNotificationStore).mockReturnValue(mockNotificationStore);

      const store = useAuthStore();

      expect(store.isAuthenticated).toBe(false);

      vi.mocked(authService.login).mockResolvedValue({
        token: "new-token",
        role: "cs",
      });

      return store
        .login({ email: "test@example.com", password: "password123" })
        .then(() => {
          expect(store.isAuthenticated).toBe(true);
        });
    });

    it("should update userRole when user changes", async () => {
      vi.mocked(authService.getStoredToken).mockReturnValue(null);
      vi.mocked(authService.getCurrentUser).mockReturnValue(null);

      const mockNotificationStore: any = {
        showSuccess: vi.fn(),
        showError: vi.fn(),
        showInfo: vi.fn(),
      };
      vi.mocked(useNotificationStore).mockReturnValue(mockNotificationStore);

      const store = useAuthStore();

      expect(store.userRole).toBeUndefined();

      vi.mocked(authService.login).mockResolvedValue({
        token: "new-token",
        role: "operation",
      });

      await store.login({
        email: "operation@example.com",
        password: "password123",
      });

      expect(store.userRole).toBe("operation");
    });
  });
});
