import type { AuthRequest, AuthResponse, User } from "@/types";
import { httpClient } from "./http-client";

export interface IAuthService {
  login(credentials: AuthRequest): Promise<AuthResponse>;
  logout(): void;
  getCurrentUser(): User | null;
  getStoredToken(): string | null;
  isAuthenticated(): boolean;
}

class AuthService implements IAuthService {
  async login(credentials: AuthRequest): Promise<AuthResponse> {
    try {
      const response = await httpClient.post<AuthResponse>(
        "/auth/login",
        credentials
      );

      const user: User = {
        id: "",
        email: credentials.email,
        role: response.role,
      };

      this.storeAuthData(response.token, user);

      return response;
    } catch (error) {
      throw error;
    }
  }

  logout(): void {
    localStorage.removeItem("token");
    localStorage.removeItem("user");
  }

  getCurrentUser(): User | null {
    try {
      const userJson = localStorage.getItem("user");
      return userJson ? JSON.parse(userJson) : null;
    } catch (error) {
      console.error("Error parsing user data:", error);
      this.logout();
      return null;
    }
  }

  getStoredToken(): string | null {
    return localStorage.getItem("token");
  }

  isAuthenticated(): boolean {
    const token = this.getStoredToken();
    const user = this.getCurrentUser();
    return !!(token && user);
  }

  private storeAuthData(token: string, user: User): void {
    localStorage.setItem("token", token);
    localStorage.setItem("user", JSON.stringify(user));
  }
}

export const authService = new AuthService();
export default authService;
