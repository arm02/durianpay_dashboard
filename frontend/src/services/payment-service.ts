import type { PaymentListResponse, PaymentFilter, SuccessResponse } from '@/types';
import { httpClient } from './http-client';

export interface IPaymentService {
  getPayments(filter: Partial<PaymentFilter>): Promise<PaymentListResponse>;
  reviewPayment(paymentId: string): Promise<SuccessResponse>;
}

class PaymentService implements IPaymentService {
  async getPayments(filter: Partial<PaymentFilter>): Promise<PaymentListResponse> {
    try {
      const params = this.buildQueryParams(filter);
      return await httpClient.get<PaymentListResponse>('/payments', params);
    } catch (error) {
      throw error;
    }
  }

  async reviewPayment(paymentId: string): Promise<SuccessResponse> {
    try {
      return await httpClient.put<SuccessResponse>(`/payment/${paymentId}/review`);
    } catch (error) {
      throw error;
    }
  }

  private buildQueryParams(filter: Partial<PaymentFilter>): Record<string, string> {
    const params: Record<string, string> = {};
    
    Object.entries(filter).forEach(([key, value]) => {
      if (value !== undefined && value !== null && value !== '') {
        params[key] = value.toString();
      }
    });
    
    return params;
  }
}

export const paymentService = new PaymentService();
export default paymentService;