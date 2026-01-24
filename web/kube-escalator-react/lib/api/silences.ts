import { fetcher, globalMutate, useSWR } from './client';
import type { SilenceRule, ApiResponse } from '@/types';

export async function getSilences() {
  return fetcher<ApiResponse<SilenceRule[]>>('/silences');
}

export async function createSilence(silence: SilenceRule) {
  return fetcher<ApiResponse>('/silences', {
    method: 'POST',
    body: JSON.stringify(silence),
  });
}

export async function deleteSilence(name: string) {
  return fetcher<ApiResponse>(`/silences/${name}`, { method: 'DELETE' });
}

// SWR hook
export function useSilences() {
  const { data, error, mutate, isLoading } = useSWR<ApiResponse<SilenceRule[]>>(
    '/silences',
    fetcher
  );
  return {
    silences: data?.data || [],
    loading: isLoading,
    error,
    refresh: mutate,
  };
}

// Mutation helpers
export async function removeSilence(name: string) {
  await deleteSilence(name);
  globalMutate('/silences');
}
