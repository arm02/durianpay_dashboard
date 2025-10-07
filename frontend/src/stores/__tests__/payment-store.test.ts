import { describe, it, expect, vi, beforeEach } from "vitest";
import { setActivePinia, createPinia } from "pinia";
import { usePaymentStore } from "../payment-store";
import { paymentService } from "../../services/payment-service";
import { useNotificationStore } from "../notification-store";
import { getPaginationInfo } from "../../utils/pagination";
import type { PaymentListResponse, PaymentFilter } from "../../types";

vi.mock("../../services/payment-service", () => ({
  paymentService: {
    getPayments: vi.fn(),
    reviewPayment: vi.fn(),
  },
}));

vi.mock("../notification-store", () => ({
  useNotificationStore: vi.fn(() => ({
    showSuccess: vi.fn(),
    showError: vi.fn(),
  })),
}));

vi.mock("../../utils/pagination", () => ({
  getPaginationInfo: vi.fn(),
}));

describe("Payment Store", () => {
  beforeEach(() => {
    setActivePinia(createPinia());
    vi.clearAllMocks();
  });

  describe("initial state", () => {
    it("should have correct initial state", () => {
      const store = usePaymentStore();

      expect(store.paymentData).toBeNull();
      expect(store.isLoading).toBe(false);
      expect(store.error).toBeNull();
      expect(store.currentFilter).toEqual({
        page: 1,
        limit: 10,
        sort_by: "created_at",
        sort_order: "desc",
      });
    });
  });

  describe("getters", () => {
    it("should return empty array for payments when no data", () => {
      const store = usePaymentStore();

      expect(store.payments).toEqual([]);
    });

    it("should return null for summary when no data", () => {
      const store = usePaymentStore();

      expect(store.summary).toBeNull();
    });

    it("should return 0 for totalCount when no data", () => {
      const store = usePaymentStore();

      expect(store.totalCount).toBe(0);
    });

    it("should return null for paginationInfo when no data", () => {
      const store = usePaymentStore();

      expect(store.paginationInfo).toBeNull();
    });

    it("should return correct values when payment data exists", async () => {
      const mockResponse: PaymentListResponse = {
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
        page: 1,
        limit: 10,
        total_count: 1,
      };

      const mockPaginationInfo = {
        currentPage: 1,
        totalPages: 1,
        hasNext: false,
        hasPrev: false,
      };

      vi.mocked(paymentService.getPayments).mockResolvedValue(mockResponse);
      vi.mocked(getPaginationInfo).mockReturnValue(mockPaginationInfo);
      const mockNotificationStore: any = {
        showSuccess: vi.fn(),
        showError: vi.fn(),
      };
      vi.mocked(useNotificationStore).mockReturnValue(mockNotificationStore);

      const store = usePaymentStore();
      await store.fetchPayments();

      expect(store.payments).toEqual(mockResponse.payments);
      expect(store.summary).toEqual(mockResponse.summary);
      expect(store.totalCount).toBe(1);
      expect(store.paginationInfo).toEqual(mockPaginationInfo);
    });
  });

  describe("fetchPayments", () => {
    it("should fetch payments successfully", async () => {
      const mockResponse: PaymentListResponse = {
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
        page: 1,
        limit: 10,
        total_count: 1,
      };

      vi.mocked(paymentService.getPayments).mockResolvedValue(mockResponse);
      const mockNotificationStore: any = {
        showSuccess: vi.fn(),
        showError: vi.fn(),
      };
      vi.mocked(useNotificationStore).mockReturnValue(mockNotificationStore);

      const store = usePaymentStore();
      await store.fetchPayments();

      expect(paymentService.getPayments).toHaveBeenCalledWith({
        page: 1,
        limit: 10,
        sort_by: "created_at",
        sort_order: "desc",
      });
      expect(store.paymentData).toEqual(mockResponse);
      expect(store.isLoading).toBe(false);
      expect(store.error).toBeNull();
    });

    it("should update filter when provided", async () => {
      const mockResponse: PaymentListResponse = {
        payments: [],
        summary: { total: 0, completed: 0, processing: 0, failed: 0 },
        page: 2,
        limit: 25,
        total_count: 0,
      };

      vi.mocked(paymentService.getPayments).mockResolvedValue(mockResponse);
      const mockNotificationStore: any = {
        showSuccess: vi.fn(),
        showError: vi.fn(),
      };
      vi.mocked(useNotificationStore).mockReturnValue(mockNotificationStore);

      const store = usePaymentStore();
      const newFilter: Partial<PaymentFilter> = {
        page: 2,
        limit: 25,
        status: "processing",
      };

      await store.fetchPayments(newFilter);

      expect(store.currentFilter).toEqual({
        page: 2,
        limit: 25,
        sort_by: "created_at",
        sort_order: "desc",
        status: "processing",
      });
      expect(paymentService.getPayments).toHaveBeenCalledWith({
        page: 2,
        limit: 25,
        sort_by: "created_at",
        sort_order: "desc",
        status: "processing",
      });
    });

    it("should handle fetch error", async () => {
      const mockError = new Error("Network error");
      vi.mocked(paymentService.getPayments).mockRejectedValue(mockError);
      const mockNotificationStore: any = {
        showSuccess: vi.fn(),
        showError: vi.fn(),
      };
      vi.mocked(useNotificationStore).mockReturnValue(mockNotificationStore);

      const store = usePaymentStore();
      await store.fetchPayments();

      expect(store.error).toBe("Network error");
      expect(store.isLoading).toBe(false);
      expect(mockNotificationStore.showError).toHaveBeenCalledWith(
        "Network error"
      );
    });

    it("should handle error without message", async () => {
      const mockError = new Error();
      mockError.message = "";
      vi.mocked(paymentService.getPayments).mockRejectedValue(mockError);
      const mockNotificationStore: any = {
        showSuccess: vi.fn(),
        showError: vi.fn(),
      };
      vi.mocked(useNotificationStore).mockReturnValue(mockNotificationStore);

      const store = usePaymentStore();
      await store.fetchPayments();

      expect(store.error).toBe("Failed to fetch payments");
      expect(mockNotificationStore.showError).toHaveBeenCalledWith(
        "Failed to fetch payments"
      );
    });

    it("should set loading state correctly", async () => {
      let resolvePayments: (value: any) => void;
      const paymentsPromise = new Promise((resolve) => {
        resolvePayments = resolve;
      });

      vi.mocked(paymentService.getPayments).mockImplementation(
        () => paymentsPromise
      );
      const mockNotificationStore: any = {
        showSuccess: vi.fn(),
        showError: vi.fn(),
      };
      vi.mocked(useNotificationStore).mockReturnValue(mockNotificationStore);

      const store = usePaymentStore();
      const fetchPromise = store.fetchPayments();

      expect(store.isLoading).toBe(true);

      resolvePayments!({
        payments: [],
        summary: { total: 0, completed: 0, processing: 0, failed: 0 },
        page: 1,
        limit: 10,
        total: 0,
        total_count: 0,
      });

      await fetchPromise;

      expect(store.isLoading).toBe(false);
    });
  });

  describe("reviewPayment", () => {
    it("should review payment successfully", async () => {
      const mockResponse = { message: "success" };
      const mockPaymentResponse: PaymentListResponse = {
        payments: [],
        summary: { total: 0, completed: 0, processing: 0, failed: 0 },
        page: 1,
        limit: 10,
        total_count: 0,
      };

      vi.mocked(paymentService.reviewPayment).mockResolvedValue(mockResponse);
      vi.mocked(paymentService.getPayments).mockResolvedValue(
        mockPaymentResponse
      );
      const mockNotificationStore: any = {
        showSuccess: vi.fn(),
        showError: vi.fn(),
      };
      vi.mocked(useNotificationStore).mockReturnValue(mockNotificationStore);

      const store = usePaymentStore();
      await store.reviewPayment("PAY_001");

      expect(paymentService.reviewPayment).toHaveBeenCalledWith("PAY_001");
      expect(mockNotificationStore.showSuccess).toHaveBeenCalledWith(
        "Payment reviewed successfully"
      );
      expect(paymentService.getPayments).toHaveBeenCalled(); 
    });

    it("should handle review error", async () => {
      const mockError = new Error("Payment not found");
      vi.mocked(paymentService.reviewPayment).mockRejectedValue(mockError);
      const mockNotificationStore: any = {
        showSuccess: vi.fn(),
        showError: vi.fn(),
      };
      vi.mocked(useNotificationStore).mockReturnValue(mockNotificationStore);

      const store = usePaymentStore();
      await store.reviewPayment("PAY_999");

      expect(mockNotificationStore.showError).toHaveBeenCalledWith(
        "Payment not found"
      );
    });

    it("should handle error without message", async () => {
      const mockError = new Error();
      mockError.message = "";
      vi.mocked(paymentService.reviewPayment).mockRejectedValue(mockError);
      const mockNotificationStore: any = {
        showSuccess: vi.fn(),
        showError: vi.fn(),
      };
      vi.mocked(useNotificationStore).mockReturnValue(mockNotificationStore);

      const store = usePaymentStore();
      await store.reviewPayment("PAY_001");

      expect(mockNotificationStore.showError).toHaveBeenCalledWith(
        "Failed to review payment"
      );
    });
  });

  describe("updateFilter", () => {
    it("should update filter and fetch payments", async () => {
      const mockResponse: PaymentListResponse = {
        payments: [],
        summary: { total: 0, completed: 0, processing: 0, failed: 0 },
        page: 1,
        limit: 10,
        total_count: 0,
      };

      vi.mocked(paymentService.getPayments).mockResolvedValue(mockResponse);
      const mockNotificationStore: any = {
        showSuccess: vi.fn(),
        showError: vi.fn(),
      };
      vi.mocked(useNotificationStore).mockReturnValue(mockNotificationStore);

      const store = usePaymentStore();
      await store.updateFilter({ status: "completed", page: 2 });

      expect(store.currentFilter).toEqual({
        page: 2,
        limit: 10,
        sort_by: "created_at",
        sort_order: "desc",
        status: "completed",
      });
      expect(paymentService.getPayments).toHaveBeenCalledWith({
        page: 2,
        limit: 10,
        sort_by: "created_at",
        sort_order: "desc",
        status: "completed",
      });
    });
  });

  describe("resetFilter", () => {
    it("should reset filter to default and fetch payments", async () => {
      const mockResponse: PaymentListResponse = {
        payments: [],
        summary: { total: 0, completed: 0, processing: 0, failed: 0 },
        page: 1,
        limit: 10,
        total_count: 0,
      };

      vi.mocked(paymentService.getPayments).mockResolvedValue(mockResponse);
      const mockNotificationStore: any = {
        showSuccess: vi.fn(),
        showError: vi.fn(),
      };
      vi.mocked(useNotificationStore).mockReturnValue(mockNotificationStore);

      const store = usePaymentStore();

      await store.updateFilter({ page: 3, status: "failed", limit: 25 });
      expect(store.currentFilter.page).toBe(3);
      expect(store.currentFilter.status).toBe("failed");
      expect(store.currentFilter.limit).toBe(25);

      await store.resetFilter();

      expect(store.currentFilter).toEqual({
        page: 1,
        limit: 10,
        sort_by: "created_at",
        sort_order: "desc",
      });
      expect(paymentService.getPayments).toHaveBeenLastCalledWith({
        page: 1,
        limit: 10,
        sort_by: "created_at",
        sort_order: "desc",
      });
    });
  });

  describe("changePage", () => {
    it("should change page and fetch payments", async () => {
      const mockResponse: PaymentListResponse = {
        payments: [],
        summary: { total: 0, completed: 0, processing: 0, failed: 0 },
        page: 3,
        limit: 10,
        total_count: 0,
      };

      vi.mocked(paymentService.getPayments).mockResolvedValue(mockResponse);
      const mockNotificationStore: any = {
        showSuccess: vi.fn(),
        showError: vi.fn(),
      };
      vi.mocked(useNotificationStore).mockReturnValue(mockNotificationStore);

      const store = usePaymentStore();
      await store.changePage(3);

      expect(store.currentFilter.page).toBe(3);
      expect(paymentService.getPayments).toHaveBeenCalledWith({
        page: 3,
        limit: 10,
        sort_by: "created_at",
        sort_order: "desc",
      });
    });
  });

  describe("changeSort", () => {
    it("should change sort and reset to first page", async () => {
      const mockResponse: PaymentListResponse = {
        payments: [],
        summary: { total: 0, completed: 0, processing: 0, failed: 0 },
        page: 1,
        limit: 10,
        total_count: 0,
      };

      vi.mocked(paymentService.getPayments).mockResolvedValue(mockResponse);
      const mockNotificationStore: any = {
        showSuccess: vi.fn(),
        showError: vi.fn(),
      };
      vi.mocked(useNotificationStore).mockReturnValue(mockNotificationStore);

      const store = usePaymentStore();
      await store.changePage(3);
      expect(store.currentFilter.page).toBe(3);

      await store.changeSort("amount");

      expect(store.currentFilter).toEqual({
        page: 1, 
        limit: 10,
        sort_by: "amount",
        sort_order: "desc",
      });
    });

    it("should toggle sort order when same field", async () => {
      const mockResponse: PaymentListResponse = {
        payments: [],
        summary: { total: 0, completed: 0, processing: 0, failed: 0 },
        page: 1,
        limit: 10,
        total_count: 0,
      };

      vi.mocked(paymentService.getPayments).mockResolvedValue(mockResponse);
      const mockNotificationStore: any = {
        showSuccess: vi.fn(),
        showError: vi.fn(),
      };
      vi.mocked(useNotificationStore).mockReturnValue(mockNotificationStore);

      const store = usePaymentStore();

      expect(store.currentFilter.sort_by).toBe("created_at");
      expect(store.currentFilter.sort_order).toBe("desc");

      await store.changeSort("created_at");
      expect(store.currentFilter.sort_order).toBe("asc");

      await store.changeSort("created_at");
      expect(store.currentFilter.sort_order).toBe("desc");
    });

    it("should set desc for new field", async () => {
      const mockResponse: PaymentListResponse = {
        payments: [],
        summary: { total: 0, completed: 0, processing: 0, failed: 0 },
        page: 1,
        limit: 10,
        total_count: 0,
      };

      vi.mocked(paymentService.getPayments).mockResolvedValue(mockResponse);
      const mockNotificationStore: any = {
        showSuccess: vi.fn(),
        showError: vi.fn(),
      };
      vi.mocked(useNotificationStore).mockReturnValue(mockNotificationStore);

      const store = usePaymentStore();

      await store.changeSort("amount");

      expect(store.currentFilter.sort_by).toBe("amount");
      expect(store.currentFilter.sort_order).toBe("desc");
    });
  });

  describe("reactive updates", () => {
    it("should update computed properties when paymentData changes", async () => {
      const mockResponse: PaymentListResponse = {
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
        page: 1,
        limit: 10,
        total_count: 1,
      };

      vi.mocked(paymentService.getPayments).mockResolvedValue(mockResponse);
      const mockNotificationStore: any = {
        showSuccess: vi.fn(),
        showError: vi.fn(),
      };
      vi.mocked(useNotificationStore).mockReturnValue(mockNotificationStore);

      const store = usePaymentStore();

      expect(store.payments).toEqual([]);
      expect(store.summary).toBeNull();
      expect(store.totalCount).toBe(0);

      await store.fetchPayments();

      expect(store.payments).toEqual(mockResponse.payments);
      expect(store.summary).toEqual(mockResponse.summary);
      expect(store.totalCount).toBe(1);
    });
  });
});
