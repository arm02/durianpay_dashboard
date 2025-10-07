import type { PaginationInfo } from '@/types';

export const getPaginationInfo = (
  page: number, 
  limit: number, 
  total: number
): PaginationInfo => {
  const start = Math.min((page - 1) * limit + 1, total);
  const end = Math.min(page * limit, total);
  const totalPages = Math.ceil(total / limit);
  
  return {
    start,
    end,
    total,
    totalPages,
    hasPrevious: page > 1,
    hasNext: page < totalPages,
  };
};