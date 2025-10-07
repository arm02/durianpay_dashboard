<template>
  <div class="table-section card">
    <div class="table-container">
      <table class="table">
        <thead>
          <tr>
            <th 
              v-for="column in columns" 
              :key="column.key"
              :class="{
                'sortable': column.sortable,
                'sorted': sortBy === column.key
              }"
              @click="column.sortable ? handleSort(column.key) : null"
            >
              {{ column.label }}
              <span v-if="column.sortable">{{ getSortIcon(column.key) }}</span>
            </th>
          </tr>
        </thead>
        <tbody>
          <tr v-if="loading">
            <td :colspan="columns.length" class="text-center">
              <LoadingSpinner center :message="loadingMessage" />
            </td>
          </tr>
          <tr v-else-if="data.length === 0">
            <td :colspan="columns.length" class="text-center text-gray-500">
              {{ emptyMessage || 'No data found' }}
            </td>
          </tr>
          <tr v-else v-for="item in data" :key="getRowKey(item)">
            <td v-for="column in columns" :key="column.key">
              <slot 
                :name="column.key" 
                :item="item" 
                :value="getNestedValue(item, column.key)"
                :column="column"
              >
                {{ getNestedValue(item, column.key) }}
              </slot>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- Pagination -->
    <div v-if="pagination && pagination.totalPages > 1" class="pagination">
      <div class="pagination-info">
        Showing {{ pagination.start }} to {{ pagination.end }} 
        of {{ pagination.total }} results
      </div>
      <div class="pagination-controls">
        <button
          @click="$emit('page-change', pagination.currentPage - 1)"
          :disabled="!pagination.hasPrevious"
          class="btn btn--secondary"
        >
          ⬅️ Previous
        </button>
        <span class="pagination-current">
          Page {{ pagination.currentPage }} of {{ pagination.totalPages }}
        </span>
        <button
          @click="$emit('page-change', pagination.currentPage + 1)"
          :disabled="!pagination.hasNext"
          class="btn btn--secondary"
        >
          Next ➡️
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import LoadingSpinner from '@/components/LoadingSpinner.vue';

export interface TableColumn {
  key: string;
  label: string;
  sortable?: boolean;
}

export interface TablePagination {
  currentPage: number;
  totalPages: number;
  total: number;
  start: number;
  end: number;
  hasPrevious: boolean;
  hasNext: boolean;
}

interface Props {
  columns: TableColumn[];
  data: any[];
  loading?: boolean;
  loadingMessage?: string;
  emptyMessage?: string;
  sortBy?: string;
  sortOrder?: 'asc' | 'desc';
  pagination?: TablePagination;
  rowKey?: string;
}

const props = withDefaults(defineProps<Props>(), {
  loading: false,
  loadingMessage: 'Loading...',
  emptyMessage: 'No data found',
  sortOrder: 'asc',
  rowKey: 'id',
});

const emit = defineEmits<{
  sort: [field: string];
  'page-change': [page: number];
}>();

const handleSort = (field: string): void => {
  emit('sort', field);
};

const getSortIcon = (field: string): string => {
  if (props.sortBy !== field) {
    return '↕️';
  }
  return props.sortOrder === 'asc' ? '⬆️' : '⬇️';
};

const getRowKey = (item: any): string | number => {
  return getNestedValue(item, props.rowKey);
};

const getNestedValue = (obj: any, path: string): any => {
  return path.split('.').reduce((current, key) => current?.[key], obj);
};
</script>

<style lang="scss" scoped>
.table-section {
  margin-bottom: var(--spacing-8);

  .table-container {
    overflow-x: auto;
  }

  .table {
    width: 100%;
    border-collapse: collapse;

    th,
    td {
      text-align: left;
      padding: var(--spacing-3) var(--spacing-4);
      border-bottom: 1px solid var(--color-gray-200);
    }

    th {
      background-color: var(--color-gray-50);
      font-weight: 600;
      color: var(--color-gray-700);
      
      &.sortable {
        cursor: pointer;
        user-select: none;
        transition: background-color var(--transition-fast);

        &:hover {
          background-color: var(--color-gray-100);
        }
      }

      &.sorted {
        background-color: var(--color-gray-100);
        color: var(--color-gray-900);
      }
    }

    td {
      color: var(--color-gray-900);
    }

    tbody tr {
      transition: background-color var(--transition-fast);

      &:hover {
        background-color: var(--color-gray-25);
      }
    }
  }

  .pagination {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: var(--spacing-4) var(--spacing-6);
    border-top: 1px solid var(--color-gray-200);
    background-color: var(--color-gray-50);

    &-info {
      color: var(--color-gray-700);
      font-size: var(--font-size-sm);
    }

    &-controls {
      display: flex;
      align-items: center;
      gap: var(--spacing-4);
    }

    &-current {
      color: var(--color-gray-700);
      font-size: var(--font-size-sm);
      font-weight: 500;
    }
  }
}

/* Responsive Design */
@media (max-width: 768px) {
  .table-section {
    .pagination {
      flex-direction: column;
      gap: var(--spacing-4);

      &-controls {
        flex-wrap: wrap;
        justify-content: center;
      }
    }
  }
}

@media (max-width: 640px) {
  .table-section {
    .table-container {
      font-size: var(--font-size-sm);
    }
    
    .table {
      th,
      td {
        padding: var(--spacing-2) var(--spacing-3);
      }
    }
  }
}
</style>