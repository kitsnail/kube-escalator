import useSWR, { SWRConfiguration, mutate as globalMutate } from 'swr';

// API Base URL
export const API_BASE_URL = process.env.NEXT_PUBLIC_API_BASE_URL || '/api/v1';

// Types
export interface ApiError extends Error {
  status?: number;
  data?: unknown;
}

// Fetch wrapper with error handling
export async function fetcher<T>(
  url: string,
  options?: RequestInit
): Promise<T> {
  const response = await fetch(`${API_BASE_URL}${url}`, {
    headers: {
      'Content-Type': 'application/json',
      ...options?.headers,
    },
    ...options,
  });

  if (!response.ok) {
    const error: ApiError = new Error(
      `API request failed: ${response.statusText}`
    ) as ApiError;
    error.status = response.status;
    try {
      error.data = await response.json();
    } catch {
      // Ignore JSON parse errors
    }
    throw error;
  }

  return response.json();
}

// SWR Configuration
const swrConfig: SWRConfiguration = {
  revalidateOnFocus: false,
  revalidateOnReconnect: true,
  dedupingInterval: 5000,
  errorRetryCount: 3,
  errorRetryInterval: 5000,
};

export { useSWR, globalMutate };
export default swrConfig;
