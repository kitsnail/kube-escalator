import { fetcher, globalMutate, useSWR } from './client';
import type { Template, ApiResponse } from '@/types';

export async function getTemplates() {
  return fetcher<ApiResponse<Template[]>>('/templates');
}

export async function createTemplate(template: Template) {
  return fetcher<ApiResponse>('/templates', {
    method: 'POST',
    body: JSON.stringify(template),
  });
}

export async function updateTemplate(name: string, template: Template) {
  return fetcher<ApiResponse>(`/templates/${name}`, {
    method: 'PUT',
    body: JSON.stringify(template),
  });
}

export async function deleteTemplate(name: string) {
  return fetcher<ApiResponse>(`/templates/${name}`, { method: 'DELETE' });
}

export async function previewTemplate(template: Template, data: unknown) {
  return fetcher<ApiResponse<{ content: string }>>('/templates/preview', {
    method: 'POST',
    body: JSON.stringify({ template, data }),
  });
}

// SWR hook
export function useTemplates() {
  const { data, error, mutate, isLoading } = useSWR<ApiResponse<Template[]>>(
    '/templates',
    fetcher
  );
  return {
    templates: data?.data || [],
    loading: isLoading,
    error,
    refresh: mutate,
  };
}

// Mutation helpers
export async function mutateTemplate(template: Template) {
  if (template.name) {
    await updateTemplate(template.name, template);
  } else {
    await createTemplate(template);
  }
  globalMutate('/templates');
}

export async function removeTemplate(name: string) {
  await deleteTemplate(name);
  globalMutate('/templates');
}
