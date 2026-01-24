import { fetcher, globalMutate, useSWR } from './client';
import type { Receiver, ApiResponse } from '@/types';

export async function getReceivers() {
  return fetcher<ApiResponse<Receiver[]>>('/receivers');
}

export async function createReceiver(receiver: Receiver) {
  return fetcher<ApiResponse>('/receivers', {
    method: 'POST',
    body: JSON.stringify(receiver),
  });
}

export async function updateReceiver(name: string, receiver: Receiver) {
  return fetcher<ApiResponse>(`/receivers/${name}`, {
    method: 'PUT',
    body: JSON.stringify(receiver),
  });
}

export async function deleteReceiver(name: string) {
  return fetcher<ApiResponse>(`/receivers/${name}`, { method: 'DELETE' });
}

export async function testReceiver(name: string) {
  return fetcher<ApiResponse>(`/receivers/${name}/test`, { method: 'POST' });
}

// SWR hook
export function useReceivers() {
  const { data, error, mutate, isLoading } = useSWR<ApiResponse<Receiver[]>>(
    '/receivers',
    fetcher
  );
  return {
    receivers: data?.data || [],
    loading: isLoading,
    error,
    refresh: mutate,
  };
}

// Mutation helpers
export async function mutateReceiver(receiver: Receiver) {
  if (receiver.name) {
    await updateReceiver(receiver.name, receiver);
  } else {
    await createReceiver(receiver);
  }
  globalMutate('/receivers');
}

export async function removeReceiver(name: string) {
  await deleteReceiver(name);
  globalMutate('/receivers');
}
