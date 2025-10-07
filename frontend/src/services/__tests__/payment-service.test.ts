import { describe, it, expect, vi, beforeEach } from "vitest";
import paymentService from "../payment-service";
import { httpClient } from "../http-client";
import type { PaymentListResponse, PaymentFilter } from "../../types";

vi.mock("../http-client", () => ({
  httpClient: {
    get: vi.fn(),
    put: vi.fn(),
  },
}));

describe("Payment Service", () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  describe("getPayments", () => {
    it("should get payments successfully", async () => {
      const mockResponse: PaymentListResponse | any = {
        payments: [
          {
            id: "PAY_001",
            merchant_name: "Test Merchant",
            amount: 10000,
            currency: "IDR",
            status: "completed",
            is_reviewed: false,
            created_at: "2023-01-01T00:00:00Z",
            updated_at: "2023-01-01T00:00:00Z",
          },
        ],
        summary: {
          total: 1,
          completed: 1,
          processing: 0,
          failed: 0,
        },
        page: "1",
        limit: "10",
        total: 1,
      };

      vi.mocked(httpClient.get).mockResolvedValue(mockResponse);

      const filters: PaymentFilter | any | any = {
        page: "1",
        limit: "10",
        status: null,
        paymentId: "",
        sortBy: "created_at",
        sortOrder: "desc",
      };

      const result = await paymentService.getPayments(filters);

      expect(httpClient.get).toHaveBeenCalledWith("/payments", {
        page: "1",
        limit: "10",
        sortBy: "created_at",
        sortOrder: "desc",
      });
      expect(result).toEqual(mockResponse);
    });

    it("should include status filter when provided", async () => {
      const mockResponse: PaymentListResponse | any = {
        payments: [],
        summary: { total: 0, completed: 0, processing: 0, failed: 0 },
        page: "1",
        limit: "10",
        total: 0,
      };

      vi.mocked(httpClient.get).mockResolvedValue(mockResponse);

      const filters: PaymentFilter | any = {
        page: "1",
        limit: "10",
        status: "completed",
        paymentId: "",
        sortBy: "created_at",
        sortOrder: "desc",
      };

      await paymentService.getPayments(filters);

      expect(httpClient.get).toHaveBeenCalledWith("/payments", {
        page: "1",
        limit: "10",
        status: "completed",
        sortBy: "created_at",
        sortOrder: "desc",
      });
    });

    it("should include payment ID filter when provided", async () => {
      const mockResponse: PaymentListResponse | any = {
        payments: [],
        summary: { total: 0, completed: 0, processing: 0, failed: 0 },
        page: "1",
        limit: "10",
        total: 0,
      };

      vi.mocked(httpClient.get).mockResolvedValue(mockResponse);

      const filters: PaymentFilter | any = {
        page: "1",
        limit: "10",
        status: null,
        paymentId: "PAY_001",
        sortBy: "created_at",
        sortOrder: "desc",
      };

      await paymentService.getPayments(filters);

      expect(httpClient.get).toHaveBeenCalledWith("/payments", {
        page: "1",
        limit: "10",
        paymentId: "PAY_001",
        sortBy: "created_at",
        sortOrder: "desc",
      });
    });

    it("should handle all filters together", async () => {
      const mockResponse: PaymentListResponse | any = {
        payments: [],
        summary: { total: 0, completed: 0, processing: 0, failed: 0 },
        page: "2",
        limit: "25",
        total: 0,
      };

      vi.mocked(httpClient.get).mockResolvedValue(mockResponse);

      const filters: PaymentFilter | any = {
        page: "2",
        limit: "25",
        status: "processing",
        paymentId: "PAY_123",
        sortBy: "amount",
        sortOrder: "asc",
      };

      await paymentService.getPayments(filters);

      expect(httpClient.get).toHaveBeenCalledWith("/payments", {
        page: "2",
        limit: "25",
        status: "processing",
        paymentId: "PAY_123",
        sortBy: "amount",
        sortOrder: "asc",
      });
    });

    it("should handle network errors", async () => {
      const networkError = new Error("Network Error");
      vi.mocked(httpClient.get).mockRejectedValue(networkError);

      const filters: PaymentFilter | any = {
        page: "1",
        limit: "10",
        status: null,
        paymentId: "",
        sortBy: "created_at",
        sortOrder: "desc",
      };

      await expect(paymentService.getPayments(filters)).rejects.toThrow(
        "Network Error"
      );
    });

    it("should handle server errors", async () => {
      const serverError = {
        response: {
          status: 500,
          data: {
            error: "Internal server error",
          },
        },
      };
      vi.mocked(httpClient.get).mockRejectedValue(serverError);

      const filters: PaymentFilter | any = {
        page: "1",
        limit: "10",
        status: null,
        paymentId: "",
        sortBy: "created_at",
        sortOrder: "desc",
      };

      await expect(paymentService.getPayments(filters)).rejects.toEqual(
        serverError
      );
    });
  });

  describe("reviewPayment", () => {
    it("should review payment successfully", async () => {
      const mockResponse = {
        message: "payment reviewed successfully",
      };

      vi.mocked(httpClient.put).mockResolvedValue(mockResponse);

      const result = await paymentService.reviewPayment("PAY_001");

      expect(httpClient.put).toHaveBeenCalledWith("/payment/PAY_001/review");
      expect(result).toEqual(mockResponse);
    });

    it("should handle payment not found for review", async () => {
      const notFoundError = {
        response: {
          status: 404,
          data: {
            error: "payment not found",
          },
        },
      };
      vi.mocked(httpClient.put).mockRejectedValue(notFoundError);

      await expect(paymentService.reviewPayment("PAY_999")).rejects.toEqual(
        notFoundError
      );

      expect(httpClient.put).toHaveBeenCalledWith("/payment/PAY_999/review");
    });

    it("should handle already reviewed payment", async () => {
      const alreadyReviewedError = {
        response: {
          status: 400,
          data: {
            error: "payment already reviewed",
          },
        },
      };
      vi.mocked(httpClient.put).mockRejectedValue(alreadyReviewedError);

      await expect(paymentService.reviewPayment("PAY_001")).rejects.toEqual(
        alreadyReviewedError
      );
    });

    it("should handle forbidden access (CS user)", async () => {
      const forbiddenError = {
        response: {
          status: 403,
          data: {
            error: "forbidden",
          },
        },
      };
      vi.mocked(httpClient.put).mockRejectedValue(forbiddenError);

      await expect(paymentService.reviewPayment("PAY_001")).rejects.toEqual(
        forbiddenError
      );
    });

    it("should handle unauthorized access", async () => {
      const unauthorizedError = {
        response: {
          status: 401,
          data: {
            error: "unauthorized",
          },
        },
      };
      vi.mocked(httpClient.put).mockRejectedValue(unauthorizedError);

      await expect(paymentService.reviewPayment("PAY_001")).rejects.toEqual(
        unauthorizedError
      );
    });

    it("should handle empty payment ID", async () => {
      const mockResponse = {
        message: "payment reviewed successfully",
      };

      vi.mocked(httpClient.put).mockResolvedValue(mockResponse);

      const result = await paymentService.reviewPayment("");

      expect(httpClient.put).toHaveBeenCalledWith("/payment//review");
      expect(result).toEqual(mockResponse);
    });
  });

  describe("edge cases", () => {
    it("should handle malformed payment data", async () => {
      const malformedResponse = {
        payments: [{ invalid: "data" }],
        summary: null,
        page: "invalid",
        limit: null,
        total: undefined,
      };

      vi.mocked(httpClient.get).mockResolvedValue(malformedResponse);

      const filters: PaymentFilter | any = {
        page: "1",
        limit: "10",
        status: null,
        paymentId: "",
        sortBy: "created_at",
        sortOrder: "desc",
      };

      const result = await paymentService.getPayments(filters);

      expect(result).toEqual(malformedResponse);
    });

    it("should handle null response data", async () => {
      vi.mocked(httpClient.get).mockResolvedValue(null);

      const filters: PaymentFilter | any = {
        page: "1",
        limit: "10",
        status: null,
        paymentId: "",
        sortBy: "created_at",
        sortOrder: "desc",
      };

      const result = await paymentService.getPayments(filters);

      expect(result).toBeNull();
    });

    it("should handle undefined response", async () => {
      vi.mocked(httpClient.get).mockResolvedValue(undefined);

      const filters: PaymentFilter | any = {
        page: "1",
        limit: "10",
        status: null,
        paymentId: "",
        sortBy: "created_at",
        sortOrder: "desc",
      };

      const result = await paymentService.getPayments(filters);

      expect(result).toBeUndefined();
    });
  });

  describe("parameter sanitization", () => {
    it("should handle extreme page numbers", async () => {
      const mockResponse: PaymentListResponse | any = {
        payments: [],
        summary: { total: 0, completed: 0, processing: 0, failed: 0 },
        page: "999999",
        limit: "10",
        total: 0,
      };

      vi.mocked(httpClient.get).mockResolvedValue(mockResponse);

      const filters: PaymentFilter | any = {
        page: "999999",
        limit: "10",
        status: null,
        paymentId: "",
        sortBy: "created_at",
        sortOrder: "desc",
      };

      await paymentService.getPayments(filters);

      expect(httpClient.get).toHaveBeenCalledWith("/payments", {
        page: "999999",
        limit: "10",
        sortBy: "created_at",
        sortOrder: "desc",
      });
    });

    it("should handle extreme limit values", async () => {
      const mockResponse: PaymentListResponse | any = {
        payments: [],
        summary: { total: 0, completed: 0, processing: 0, failed: 0 },
        page: "1",
        limit: "1000",
        total: 0,
      };

      vi.mocked(httpClient.get).mockResolvedValue(mockResponse);

      const filters: PaymentFilter | any = {
        page: "1",
        limit: "1000",
        status: null,
        paymentId: "",
        sortBy: "created_at",
        sortOrder: "desc",
      };

      await paymentService.getPayments(filters);

      expect(httpClient.get).toHaveBeenCalledWith("/payments", {
        page: "1",
        limit: "1000",
        sortBy: "created_at",
        sortOrder: "desc",
      });
    });

    it("should handle very long payment ID filter", async () => {
      const longPaymentId = "PAY_" + "A".repeat(1000);
      const mockResponse: PaymentListResponse | any = {
        payments: [],
        summary: { total: 0, completed: 0, processing: 0, failed: 0 },
        page: "1",
        limit: "10",
        total: 0,
      };

      vi.mocked(httpClient.get).mockResolvedValue(mockResponse);

      const filters: PaymentFilter | any = {
        page: "1",
        limit: "10",
        status: null,
        paymentId: longPaymentId,
        sortBy: "created_at",
        sortOrder: "desc",
      };

      await paymentService.getPayments(filters);

      expect(httpClient.get).toHaveBeenCalledWith("/payments", {
        page: "1",
        limit: "10",
        paymentId: longPaymentId,
        sortBy: "created_at",
        sortOrder: "desc",
      });
    });
  });
});
