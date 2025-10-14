<template>
  <div class="dashboard-page">
    <!-- Header -->
    <DashboardHeader :user-role="authStore.userRole" :user-email="authStore.user?.email" @logout="handleLogout" />

    <main class="dashboard-main">
      <div class="container">
        <!-- Summary Cards -->
        <div v-if="paymentStore.summary" class="summary-grid">
          <div class="summary-card card">
            <div class="summary-card__content">
              <h3>Total Payments</h3>
              <p class="summary-card__number">{{ paymentStore.summary.total }}</p>
            </div>
          </div>
          <div class="summary-card card">
            <div class="summary-card__content">
              <h3>Completed</h3>
              <p class="summary-card__number summary-card__number--success">
                {{ paymentStore.summary.completed }}
              </p>
            </div>
          </div>
          <div class="summary-card card">
            <div class="summary-card__content">
              <h3>Processing</h3>
              <p class="summary-card__number summary-card__number--warning">
                {{ paymentStore.summary.processing }}
              </p>
            </div>
          </div>
          <div class="summary-card card">
            <div class="summary-card__content">
              <h3>Failed</h3>
              <p class="summary-card__number summary-card__number--error">
                {{ paymentStore.summary.failed }}
              </p>
            </div>
          </div>
        </div>

        <!-- Filters -->
        <div class="filters-section card">
          <div class="card__body">
            <div class="filters-grid">
              <div class="filter-group">
                <label for="search" class="form-label">Search by Payment ID</label>
                <div class="input-with-icon">
                  <span class="input-icon">🔍</span>
                  <input id="search" v-model="searchTerm" type="text" class="form-input"
                    placeholder="Search by Payment ID..." />
                </div>
              </div>

              <div class="filter-group">
                <label for="status-filter" class="form-label">Status Filter</label>
                <div class="input-with-icon">
                  <span class="input-icon">🔽</span>
                  <select id="status-filter" v-model="statusFilter" class="form-select">
                    <option value="">All Status</option>
                    <option value="completed">Completed</option>
                    <option value="processing">Processing</option>
                    <option value="failed">Failed</option>
                  </select>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- Payment Table -->
        <DataTable :columns="tableColumns" :data="paymentStore.payments" :loading="paymentStore.isLoading"
          loading-message="Loading payments..." empty-message="No payments found"
          :sort-by="paymentStore.currentFilter.sort_by" :sort-order="paymentStore.currentFilter.sort_order"
          :pagination="tablePagination" @sort="handleSort" @page-change="handlePageChange">
          <template #id="{ value }">
            <span class="font-medium">{{ value }}</span>
          </template>

          <template #created_at="{ value }">
            {{ formatDate(value) }}
          </template>

          <template #amount="{ item }">
            {{ formatCurrency(item.amount, item.currency) }}
          </template>

          <template #status="{ value }">
            <span :class="getPaymentStatusClass(value)">
              {{ getPaymentStatusIcon(value) }}
              {{ capitalize(value) }}
            </span>
          </template>

          <template #is_reviewed="{ value }">
            <div v-if="value" class="reviewed-indicator">
              <span class="reviewed-icon">✅</span>
              <span>Yes</span>
            </div>
            <span v-else class="text-gray-500">No</span>
          </template>

          <template #actions="{ item }" v-if="authStore.canReviewPayments">
            <button v-if="!item.is_reviewed" @click="triggerConfirmation(item.id)" class="btn btn--sm btn--primary">
              Mark as Reviewed
            </button>
          </template>
        </DataTable>
      </div>
    </main>
    <ConfirmationModal ref="confirmationModal" @confirmed="handleConfirmed" @cancelled="handleCancelled" />
  </div>
</template>

<script setup lang="ts">
import { ref, watch, onMounted, computed } from 'vue';
import { useRouter } from 'vue-router';
import { useAuthStore } from '@/stores/auth-store';
import { usePaymentStore } from '@/stores/payment-store';
import DashboardHeader from '@/components/DashboardHeader.vue';
import DataTable from '@/components/DataTable.vue';
import type { TableColumn, TablePagination } from '@/components/DataTable.vue';
import { formatCurrency, formatDate, getPaymentStatusClass, getPaymentStatusIcon, capitalize } from '@/utils/formatters';
import { debounce } from '@/utils/debounce';
import type { PaymentStatus } from '@/types';

import ConfirmationModal from '../components/ConfirmationDialog.vue';

const confirmationModal = ref<any>(null);
const selectedPaymentId = ref<string>("");

const triggerConfirmation = async (payment_id: string) => {
  // You can customize the title and message when calling show
  selectedPaymentId.value = payment_id;
  confirmationModal.value.show(payment_id);
};

const handleConfirmed = () => {
  console.log('Action confirmed!', selectedPaymentId.value);
  handleReviewPayment(selectedPaymentId.value)
};

const handleCancelled = () => {
  selectedPaymentId.value = '';
  console.log('Action cancelled.');
};

// Router and Stores
const router = useRouter();
const authStore = useAuthStore();
const paymentStore = usePaymentStore();

// Reactive State
const searchTerm = ref('');
const statusFilter = ref<PaymentStatus | ''>('');

// Table Configuration
const tableColumns = computed<TableColumn[]>(() => {
  const columns: TableColumn[] = [
    { key: 'id', label: 'Payment ID' },
    { key: 'merchant_name', label: 'Merchant Name' },
    { key: 'created_at', label: 'Date', sortable: true },
    { key: 'amount', label: 'Amount', sortable: true },
    { key: 'status', label: 'Status' },
    { key: 'is_reviewed', label: 'Reviewed' },
  ];

  if (authStore.canReviewPayments) {
    columns.push({ key: 'actions', label: 'Actions' });
  }

  return columns;
});

const tablePagination = computed<TablePagination | undefined>(() => {
  if (!paymentStore.paginationInfo) return undefined;

  return {
    currentPage: paymentStore.currentFilter.page,
    totalPages: paymentStore.paginationInfo.totalPages,
    total: paymentStore.paginationInfo.total,
    start: paymentStore.paginationInfo.start,
    end: paymentStore.paginationInfo.end,
    hasPrevious: paymentStore.paginationInfo.hasPrevious,
    hasNext: paymentStore.paginationInfo.hasNext,
  };
});

// Debounced search
const debouncedSearch = debounce((term: string) => {
  paymentStore.updateFilter({
    payment_id: term || undefined,
    page: 1,
  });
}, 300);

// Watchers
watch(searchTerm, (newTerm) => {
  debouncedSearch(newTerm);
});

watch(statusFilter, (newStatus) => {
  paymentStore.updateFilter({
    status: newStatus || undefined,
    page: 1,
  });
});

// Methods
const handleLogout = (): void => {
  authStore.logout();
  router.push({ name: 'Login' });
};

const handleSort = (field: string): void => {
  paymentStore.changeSort(field);
};

const handlePageChange = (page: number): void => {
  paymentStore.changePage(page);
};

const handleReviewPayment = async (paymentId: string): Promise<void> => {
  await paymentStore.reviewPayment(paymentId);
  selectedPaymentId.value = '';
};


// Lifecycle
onMounted(() => {
  paymentStore.fetchPayments();
});
</script>

<style lang="scss" scoped>
.dashboard-page {
  min-height: 100vh;
  background-color: var(--color-gray-50);
}


.dashboard-main {
  padding: var(--spacing-8) 0;

  .summary-grid {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
    gap: var(--spacing-6);
    margin-bottom: var(--spacing-8);
  }

  .summary-card__content {
    padding: var(--spacing-6);

    h3 {
      color: var(--color-gray-600);
      font-size: var(--font-size-sm);
      font-weight: 500;
      margin-bottom: var(--spacing-2);
    }
  }

  .summary-card__number {
    font-size: var(--font-size-3xl);
    font-weight: 700;
    color: var(--color-gray-900);
    margin: 0;

    &--success {
      color: var(--color-success);
    }

    &--warning {
      color: var(--color-warning);
    }

    &--error {
      color: var(--color-error);
    }
  }

  .filters-section {
    margin-bottom: var(--spacing-8);

    .filters-grid {
      display: grid;
      grid-template-columns: repeat(auto-fit, minmax(300px, 1fr));
      gap: var(--spacing-4);

      .filter-group {
        display: flex;
        flex-direction: column;
      }
    }
  }

  .input-with-icon {
    position: relative;
    display: flex;
    align-items: center;

    .input-icon {
      position: absolute;
      left: var(--spacing-3);
      z-index: 1;
      font-size: var(--font-size-base);
    }

    .form-input,
    .form-select {
      padding-left: calc(var(--spacing-8) + var(--spacing-2));
    }
  }

  .reviewed-indicator {
    display: flex;
    align-items: center;
    gap: var(--spacing-1);
    color: var(--color-success);
    font-weight: 500;
  }
}

/* Responsive Design */
@media (max-width: 768px) {
  .dashboard-main {
    .summary-grid {
      grid-template-columns: 1fr;
    }

    .filters-section .filters-grid {
      grid-template-columns: 1fr;
    }
  }
}
</style>