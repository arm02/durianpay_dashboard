import { describe, it, expect, vi, beforeEach } from "vitest";
import authService from "../auth-service";
import { httpClient } from "../http-client";
import type { AuthResponse, AuthRequest } from "../../types";

vi.mock("../http-client", () => ({
  httpClient: {
    post: vi.fn(),
  },
}));

describe("Auth Service", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    localStorage.clear();
  });

  describe("login", () => {
    it("should login successfully", async () => {
      const mockResponse: AuthResponse = {
        token: "mock-jwt-token",
        role: "cs",
      };

      vi.mocked(httpClient.post).mockResolvedValue(mockResponse);

      const credentials: AuthRequest = {
        email: "test@example.com",
        password: "password123",
      };

      const result = await authService.login(credentials);

      expect(httpClient.post).toHaveBeenCalledWith("/auth/login", credentials);
      expect(result).toEqual(mockResponse);

      expect(localStorage.setItem).toHaveBeenCalledWith(
        "token",
        mockResponse.token
      );
      expect(localStorage.setItem).toHaveBeenCalledWith(
        "user",
        JSON.stringify({
          id: "",
          email: "test@example.com",
          role: "cs",
        })
      );
    });

    it("should handle login failure", async () => {
      const mockError = new Error("Invalid credentials");
      vi.mocked(httpClient.post).mockRejectedValue(mockError);

      const credentials: AuthRequest = {
        email: "test@example.com",
        password: "wrongpassword",
      };

      await expect(authService.login(credentials)).rejects.toThrow(
        "Invalid credentials"
      );

      expect(httpClient.post).toHaveBeenCalledWith("/auth/login", credentials);
      expect(localStorage.setItem).not.toHaveBeenCalled();
    });

    it("should handle network errors", async () => {
      const networkError = new Error("Network Error");
      vi.mocked(httpClient.post).mockRejectedValue(networkError);

      const credentials: AuthRequest = {
        email: "test@example.com",
        password: "password123",
      };

      await expect(authService.login(credentials)).rejects.toThrow(
        "Network Error"
      );
    });

    it("should handle operation role login", async () => {
      const mockResponse: AuthResponse = {
        token: "operation-token",
        role: "operation",
      };

      vi.mocked(httpClient.post).mockResolvedValue(mockResponse);

      const credentials: AuthRequest = {
        email: "operation@example.com",
        password: "password123",
      };

      const result = await authService.login(credentials);

      expect(result).toEqual(mockResponse);
      expect(localStorage.setItem).toHaveBeenCalledWith(
        "user",
        JSON.stringify({
          id: "",
          email: "operation@example.com",
          role: "operation",
        })
      );
    });
  });

  describe("logout", () => {
    it("should clear stored authentication data", () => {
      authService.logout();

      expect(localStorage.removeItem).toHaveBeenCalledWith("token");
      expect(localStorage.removeItem).toHaveBeenCalledWith("user");
    });
  });

  describe("getCurrentUser", () => {
    it("should return stored user", () => {
      const mockUser = {
        id: "1",
        email: "test@example.com",
        role: "cs",
      };

      vi.mocked(localStorage.getItem).mockReturnValue(JSON.stringify(mockUser));

      const result = authService.getCurrentUser();

      expect(localStorage.getItem).toHaveBeenCalledWith("user");
      expect(result).toEqual(mockUser);
    });

    it("should return null when no user stored", () => {
      vi.mocked(localStorage.getItem).mockReturnValue(null);

      const result = authService.getCurrentUser();

      expect(result).toBeNull();
    });

    it("should handle invalid JSON and logout", () => {
      vi.mocked(localStorage.getItem).mockReturnValue("invalid-json");
      const logoutSpy = vi.spyOn(authService, "logout");

      const result = authService.getCurrentUser();

      expect(result).toBeNull();
      expect(logoutSpy).toHaveBeenCalled();
    });

    it("should handle empty string", () => {
      vi.mocked(localStorage.getItem).mockReturnValue("");

      const result = authService.getCurrentUser();

      expect(result).toBeNull();
    });
  });

  describe("getStoredToken", () => {
    it("should return stored token", () => {
      const mockToken = "mock-jwt-token";
      vi.mocked(localStorage.getItem).mockReturnValue(mockToken);

      const result = authService.getStoredToken();

      expect(localStorage.getItem).toHaveBeenCalledWith("token");
      expect(result).toBe(mockToken);
    });

    it("should return null when no token stored", () => {
      vi.mocked(localStorage.getItem).mockReturnValue(null);

      const result = authService.getStoredToken();

      expect(result).toBeNull();
    });
  });

  describe("isAuthenticated", () => {
    it("should return true when both token and user exist", () => {
      vi.mocked(localStorage.getItem)
        .mockReturnValueOnce("mock-token")
        .mockReturnValueOnce(
          '{"id":"1","email":"test@example.com","role":"cs"}'
        );

      const result = authService.isAuthenticated();

      expect(result).toBe(true);
    });

    it("should return false when token exists but no user", () => {
      vi.mocked(localStorage.getItem)
        .mockReturnValueOnce("mock-token")
        .mockReturnValueOnce(null);

      const result = authService.isAuthenticated();

      expect(result).toBe(false);
    });

    it("should return false when user exists but no token", () => {
      vi.mocked(localStorage.getItem)
        .mockReturnValueOnce(null)
        .mockReturnValueOnce(
          '{"id":"1","email":"test@example.com","role":"cs"}'
        );

      const result = authService.isAuthenticated();

      expect(result).toBe(false);
    });

    it("should return false when neither token nor user exist", () => {
      vi.mocked(localStorage.getItem).mockReturnValue(null);

      const result = authService.isAuthenticated();

      expect(result).toBe(false);
    });
  });

  describe("edge cases", () => {
    it("should handle special characters in credentials", async () => {
      const mockResponse: AuthResponse = {
        token: "special-token",
        role: "cs",
      };

      vi.mocked(httpClient.post).mockResolvedValue(mockResponse);

      const credentials: AuthRequest = {
        email: "test+special@example.com",
        password: "p@ssw0rd!@#",
      };

      const result = await authService.login(credentials);

      expect(httpClient.post).toHaveBeenCalledWith("/auth/login", credentials);
      expect(result).toEqual(mockResponse);
    });

    it("should handle very long email addresses", async () => {
      const longEmail = "a".repeat(100) + "@example.com";
      const mockResponse: AuthResponse = {
        token: "long-email-token",
        role: "operation",
      };

      vi.mocked(httpClient.post).mockResolvedValue(mockResponse);

      const credentials: AuthRequest = {
        email: longEmail,
        password: "password123",
      };

      const result = await authService.login(credentials);

      expect(result).toEqual(mockResponse);
      expect(localStorage.setItem).toHaveBeenCalledWith(
        "user",
        JSON.stringify({
          id: "",
          email: longEmail,
          role: "operation",
        })
      );
    });

    it("should handle malformed user data in localStorage", () => {
      vi.mocked(localStorage.getItem).mockReturnValue('{"invalid": json}');
      const logoutSpy = vi.spyOn(authService, "logout");

      const result = authService.getCurrentUser();

      expect(result).toBeNull();
      expect(logoutSpy).toHaveBeenCalled();
    });

    it("should handle localStorage access errors gracefully", () => {
      vi.mocked(localStorage.getItem).mockImplementation(() => {
        throw new Error("localStorage access denied");
      });

      expect(() => authService.getStoredToken()).toThrow(
        "localStorage access denied"
      );

      const user = authService.getCurrentUser();
      expect(user).toBeNull();

      expect(() => authService.isAuthenticated()).toThrow(
        "localStorage access denied"
      );
    });
  });
});
