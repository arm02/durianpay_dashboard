import axios, {
  type AxiosInstance,
  type AxiosResponse,
  type AxiosError,
} from "axios";
import type { ApiError } from "@/types";
import { ref } from "vue";

class HttpClient {
  private client: AxiosInstance;
  private idempotencyKey = ref<string | null>(null);

  constructor(baseURL: string) {
    this.client = axios.create({
      baseURL,
      timeout: 10000,
      headers: {
        "Content-Type": "application/json",
      },
    });

    this.setupInterceptors();
  }

  private setupInterceptors(): void {
    // Request interceptor - Add auth token
    this.client.interceptors.request.use(
      (config) => {
        const token = this.getStoredToken();
        if (token) {
          config.headers.Authorization = `Bearer ${token}`;
        }

        const method = config.method?.toUpperCase();
        if (
          ["POST", "PUT", "PATCH"].includes(method || "") &&
          this.idempotencyKey.value
        ) {
          config.headers["Idempotency-Key"] = this.idempotencyKey.value;
        }
        return config;
      },
      (error) => Promise.reject(error)
    );

    // Response interceptor - Handle errors
    this.client.interceptors.response.use(
      (response) => response,
      (error: AxiosError) => {
        if (error.response?.status === 401) {
          this.handleUnauthorized();
        }
        return Promise.reject(this.formatError(error));
      }
    );
  }

  public setIdempotencyKey(key: string | null): void {
    this.idempotencyKey.value = key;
  }

  private getStoredToken(): string | null {
    return localStorage.getItem("token");
  }

  private handleUnauthorized(): void {
    // Only redirect if not already on login page
    if (window.location.pathname !== "/login") {
      localStorage.removeItem("token");
      localStorage.removeItem("user");
      window.location.href = "/login";
    }
  }

  private formatError(error: AxiosError): ApiError {
    if (error.response?.data) {
      return error.response.data as ApiError;
    }

    return {
      error: "network_error",
      message: error.message || "An unexpected error occurred",
    };
  }

  public async get<T>(url: string, params?: Record<string, any>): Promise<T> {
    const response: AxiosResponse<T> = await this.client.get(url, { params });
    return response.data;
  }

  public async post<T>(url: string, data?: any): Promise<T> {
    const response: AxiosResponse<T> = await this.client.post(url, data);
    return response.data;
  }

  public async put<T>(url: string, data?: any): Promise<T> {
    const response: AxiosResponse<T> = await this.client.put(url, data);
    return response.data;
  }

  public async delete<T>(url: string): Promise<T> {
    const response: AxiosResponse<T> = await this.client.delete(url);
    return response.data;
  }
}

const API_BASE_URL =
  import.meta.env.VITE_API_BASE_URL || "http://localhost:8080/dashboard/v1";
export const httpClient = new HttpClient(API_BASE_URL);
export default httpClient;
