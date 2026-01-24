import { fetcher, useSWR } from './client';
import type { Config, ApiResponse } from '@/types';

export function useConfig() {
  const { data, error, mutate, isLoading } = useSWR<ApiResponse<Config>>(
    '/config',
    fetcher
  );
  return {
    config: data?.data || null,
    loading: isLoading,
    error,
    refresh: mutate,
  };
}

export async function reloadConfig() {
  return fetcher<ApiResponse>('/config/reload', { method: 'POST' });
}

export async function validateConfig(config: Config) {
  return fetcher<ApiResponse>('/config/validate', {
    method: 'POST',
    body: JSON.stringify(config),
  });
}
