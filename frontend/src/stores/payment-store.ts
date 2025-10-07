import { defineStore } from "pinia";
import { ref, computed, readonly } from "vue";
import type { PaymentListResponse, PaymentFilter, Payment } from "@/types";
import { paymentService } from "@/services/payment-service";
import { useNotificationStore } from "./notification-store";
import { getPaginationInfo } from "@/utils/pagination";

export const usePaymentStore = defineStore("payment", () => {
  // State
  const paymentData = ref<PaymentListResponse | null>(null);
  const isLoading = ref(false);
  const error = ref<string | null>(null);
  const currentFilter = ref<PaymentFilter>({
    page: 1,
    limit: 10,
    sort_by: "created_at",
    sort_order: "desc",
  });

  // Getters
  const payments = computed(() => paymentData.value?.payments || []);
  const summary = computed(() => paymentData.value?.summary || null);
  const totalCount = computed(() => paymentData.value?.total_count || 0);

  const paginationInfo = computed(() => {
    if (!paymentData.value) return null;
    return getPaginationInfo(
      currentFilter.value.page,
      currentFilter.value.limit,
      paymentData.value.total_count
    );
  });

  // Actions
  const fetchPayments = async (
    filter?: Partial<PaymentFilter>
  ): Promise<void> => {
    const notificationStore = useNotificationStore();

    try {
      isLoading.value = true;
      error.value = null;

      // Update current filter
      if (filter) {
        currentFilter.value = { ...currentFilter.value, ...filter };
      }

      const response = await paymentService.getPayments(currentFilter.value);
      paymentData.value = response;
    } catch (err: any) {
      error.value = err.message || "Failed to fetch payments";
      const errorMessage = err.message || "Failed to fetch payments";
      notificationStore.showError(errorMessage);
    } finally {
      isLoading.value = false;
    }
  };

  const reviewPayment = async (paymentId: string): Promise<void> => {
    const notificationStore = useNotificationStore();

    try {
      await paymentService.reviewPayment(paymentId);
      notificationStore.showSuccess("Payment reviewed successfully");

      // Refresh payment data
      await fetchPayments();
    } catch (err: any) {
      const errorMessage = err.message || "Failed to review payment";
      notificationStore.showError(errorMessage);
    }
  };

  const updateFilter = async (
    newFilter: Partial<PaymentFilter>
  ): Promise<void> => {
    await fetchPayments(newFilter);
  };

  const resetFilter = async (): Promise<void> => {
    const defaultFilter: PaymentFilter = {
      page: 1,
      limit: 10,
      sort_by: "created_at",
      sort_order: "desc",
    };

    currentFilter.value = defaultFilter;
    await fetchPayments();
  };

  const changePage = async (page: number): Promise<void> => {
    await updateFilter({ page });
  };

  const changeSort = async (sortBy: string): Promise<void> => {
    const newSortOrder =
      currentFilter.value.sort_by === sortBy &&
      currentFilter.value.sort_order === "desc"
        ? "asc"
        : "desc";

    await updateFilter({
      sort_by: sortBy,
      sort_order: newSortOrder,
      page: 1, // Reset to first page when sorting
    });
  };

  return {
    paymentData: readonly(paymentData),
    isLoading: readonly(isLoading),
    error: readonly(error),
    currentFilter: readonly(currentFilter),
    payments,
    summary,
    totalCount,
    paginationInfo,
    fetchPayments,
    reviewPayment,
    updateFilter,
    resetFilter,
    changePage,
    changeSort,
  };
});
