export type UserRole = 'cs' | 'operation';

export interface User {
  id: string;
  email: string;
  role: UserRole;
}

export interface AuthRequest {
  email: string;
  password: string;
}

export interface AuthResponse {
  token: string;
  role: UserRole;
}

export type PaymentStatus = 'completed' | 'processing' | 'failed';

export interface Payment {
  id: string;
  merchant_name: string;
  amount: number;
  currency: string;
  status: PaymentStatus;
  is_reviewed: boolean;
  reviewed_by?: string;
  reviewed_at?: string;
  created_at: string;
  updated_at: string;
}

export interface PaymentSummary {
  total: number;
  completed: number;
  processing: number;
  failed: number;
}

export interface PaymentFilter {
  status?: PaymentStatus;
  payment_id?: string;
  page: number;
  limit: number;
  sort_by?: string;
  sort_order?: 'asc' | 'desc';
}

export interface PaymentListResponse {
  payments: Payment[];
  summary: PaymentSummary;
  page: number;
  limit: number;
  total_count: number;
}

export interface ApiError {
  error: string;
  message: string;
}

export interface SuccessResponse {
  message: string;
  success: boolean;
}

export interface PaginationInfo {
  start: number;
  end: number;
  total: number;
  totalPages: number;
  hasPrevious: boolean;
  hasNext: boolean;
}

export interface NotificationMessage {
  id: string;
  type: 'success' | 'error' | 'warning' | 'info';
  message: string;
  duration?: number;
}