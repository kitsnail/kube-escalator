import { fetcher } from './client';
import type { Alert, AlertMessage, ApiResponse, AlertFilters, Pagination } from '@/types';

export async function getAlerts(
  filters?: AlertFilters,
  pagination?: { page: number; size: number }
) {
  const params = new URLSearchParams();
  if (filters?.status) params.set('status', filters.status);
  if (filters?.severity) params.set('severity', filters.severity);
  if (filters?.alertname) params.set('alertname', filters.alertname);
  if (filters?.instance) params.set('instance', filters.instance);
  if (pagination) {
    params.set('page', String(pagination.page));
    params.set('size', String(pagination.size));
  }
  const queryString = params.toString();
  return fetcher<ApiResponse<{ alerts: Alert[]; total: number }>>(
    queryString ? `/alerts?${queryString}` : '/alerts'
  );
}

export async function silenceAlert(alertId: string, duration: string) {
  return fetcher<ApiResponse>(`/alerts/${alertId}/silence`, {
    method: 'POST',
    body: JSON.stringify({ duration }),
  });
}
