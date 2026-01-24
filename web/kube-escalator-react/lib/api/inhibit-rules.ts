import { fetcher, globalMutate, useSWR } from './client';
import type { InhibitRule, ApiResponse } from '@/types';

export async function getInhibitRules() {
  return fetcher<ApiResponse<InhibitRule[]>>('/inhibit-rules');
}

export async function createInhibitRule(rule: InhibitRule) {
  return fetcher<ApiResponse>('/inhibit-rules', {
    method: 'POST',
    body: JSON.stringify(rule),
  });
}

export async function deleteInhibitRule(id: string) {
  return fetcher<ApiResponse>(`/inhibit-rules/${id}`, { method: 'DELETE' });
}

// SWR hook
export function useInhibitRules() {
  const { data, error, mutate, isLoading } = useSWR<ApiResponse<InhibitRule[]>>(
    '/inhibit-rules',
    fetcher
  );
  return {
    inhibitRules: data?.data || [],
    loading: isLoading,
    error,
    refresh: mutate,
  };
}

// Mutation helpers
export async function removeInhibitRule(id: string) {
  await deleteInhibitRule(id);
  globalMutate('/inhibit-rules');
}
