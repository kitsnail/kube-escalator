import { fetcher, globalMutate } from './client';
import type { Route, ApiResponse } from '@/types';
import useSWR from 'swr';

export async function getRoutes() {
  return fetcher<ApiResponse<Route[]>>('/routes');
}

export async function createRoute(route: Route) {
  return fetcher<ApiResponse>('/routes', {
    method: 'POST',
    body: JSON.stringify(route),
  });
}

export async function updateRoute(name: string, route: Route) {
  return fetcher<ApiResponse>(`/routes/${name}`, {
    method: 'PUT',
    body: JSON.stringify(route),
  });
}

export async function deleteRoute(name: string) {
  return fetcher<ApiResponse>(`/routes/${name}`, { method: 'DELETE' });
}

// SWR hook
export function useRoutes() {
  const { data, error, mutate, isLoading } = useSWR<ApiResponse<Route[]>>(
    '/routes',
    fetcher
  );
  return {
    routes: data?.data || [],
    loading: isLoading,
    error,
    refresh: mutate,
  };
}

// Mutation helpers
export async function mutateRoute(route: Route) {
  if (route.name) {
    await updateRoute(route.name, route);
  } else {
    await createRoute(route);
  }
  globalMutate('/routes');
}

export async function removeRoute(name: string) {
  await deleteRoute(name);
  globalMutate('/routes');
}
