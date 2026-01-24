import { create } from 'zustand';
import type { Config } from '@/types';

interface ConfigState {
  config: Config | null;
  loading: boolean;
  error: string | null;
  fetchConfig: () => Promise<void>;
  reloadConfig: () => Promise<void>;
  setConfig: (config: Config | null) => void;
}

export const useConfigStore = create<ConfigState>((set, get) => ({
  config: null,
  loading: false,
  error: null,

  fetchConfig: async () => {
    set({ loading: true, error: null });
    try {
      const response = await fetch('/api/v1/config');
      if (!response.ok) {
        throw new Error('Failed to fetch config');
      }
      const data = await response.json();
      set({ config: data.data, loading: false });
    } catch (error) {
      set({
        error: error instanceof Error ? error.message : 'Unknown error',
        loading: false,
      });
    }
  },

  reloadConfig: async () => {
    set({ loading: true, error: null });
    try {
      const response = await fetch('/api/v1/config/reload', { method: 'POST' });
      if (!response.ok) {
        throw new Error('Failed to reload config');
      }
      const data = await response.json();
      set({ config: data.data, loading: false });
    } catch (error) {
      set({
        error: error instanceof Error ? error.message : 'Unknown error',
        loading: false,
      });
    }
  },

  setConfig: (config) => set({ config }),
}));
