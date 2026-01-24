import { create } from 'zustand';
import type { Alert, AlertFilters, Pagination } from '@/types';

interface AlertState {
  alerts: Alert[];
  loading: boolean;
  error: string | null;
  filters: AlertFilters;
  pagination: Pagination;
  fetchAlerts: () => Promise<void>;
  setFilters: (filters: AlertFilters) => void;
  setPagination: (pagination: Pagination) => void;
  resetFilters: () => void;
}

const defaultFilters: AlertFilters = {};
const defaultPagination: Pagination = { page: 1, size: 20, total: 0 };

export const useAlertStore = create<AlertState>((set, get) => ({
  alerts: [],
  loading: false,
  error: null,
  filters: defaultFilters,
  pagination: defaultPagination,

  fetchAlerts: async () => {
    set({ loading: true, error: null });
    try {
      const { filters, pagination } = get();
      const params = new URLSearchParams();
      Object.entries(filters).forEach(([key, value]) => {
        if (value) params.set(key, value);
      });
      params.set('page', String(pagination.page));
      params.set('size', String(pagination.size));

      const response = await fetch(`/api/v1/alerts?${params.toString()}`);
      if (!response.ok) {
        throw new Error('Failed to fetch alerts');
      }
      const data = await response.json();
      set({
        alerts: data.data?.alerts || [],
        pagination: {
          ...pagination,
          total: data.data?.total || 0,
        },
        loading: false,
      });
    } catch (error) {
      set({
        error: error instanceof Error ? error.message : 'Unknown error',
        loading: false,
      });
    }
  },

  setFilters: (filters) => set({ filters, pagination: { ...defaultPagination } }),

  setPagination: (pagination) => set((state) => ({
    pagination: { ...state.pagination, ...pagination },
  })),

  resetFilters: () => set({
    filters: defaultFilters,
    pagination: defaultPagination,
  }),
}));
