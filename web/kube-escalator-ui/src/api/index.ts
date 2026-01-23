import request from '@/utils/request'
import type { Config, Route, Receiver, Template, SilenceRule, InhibitRule, ApiResponse } from '@/types'

// Config API
export const configApi = {
  // Get current config
  getConfig(): Promise<ApiResponse<Config>> {
    return request.get('/config')
  },

  // Validate config
  validateConfig(config: Config): Promise<ApiResponse> {
    return request.post('/config/validate', config)
  },

  // Reload config
  reloadConfig(): Promise<ApiResponse> {
    return request.post('/config/reload')
  },
}

// Routes API
export const routesApi = {
  // Get all routes
  getRoutes(): Promise<ApiResponse<Route[]>> {
    return request.get('/routes')
  },

  // Create route
  createRoute(route: Route): Promise<ApiResponse> {
    return request.post('/routes', route)
  },

  // Update route
  updateRoute(name: string, route: Route): Promise<ApiResponse> {
    return request.put(`/routes/${name}`, route)
  },

  // Delete route
  deleteRoute(name: string): Promise<ApiResponse> {
    return request.delete(`/routes/${name}`)
  },
}

// Receivers API
export const receiversApi = {
  // Get all receivers
  getReceivers(): Promise<ApiResponse<Receiver[]>> {
    return request.get('/receivers')
  },

  // Create receiver
  createReceiver(receiver: Receiver): Promise<ApiResponse> {
    return request.post('/receivers', receiver)
  },

  // Update receiver
  updateReceiver(name: string, receiver: Receiver): Promise<ApiResponse> {
    return request.put(`/receivers/${name}`, receiver)
  },

  // Delete receiver
  deleteReceiver(name: string): Promise<ApiResponse> {
    return request.delete(`/receivers/${name}`)
  },

  // Test receiver
  testReceiver(name: string): Promise<ApiResponse> {
    return request.post(`/receivers/${name}/test`)
  },
}

// Templates API
export const templatesApi = {
  // Get all templates
  getTemplates(): Promise<ApiResponse<Template[]>> {
    return request.get('/templates')
  },

  // Create template
  createTemplate(template: Template): Promise<ApiResponse> {
    return request.post('/templates', template)
  },

  // Update template
  updateTemplate(name: string, template: Template): Promise<ApiResponse> {
    return request.put(`/templates/${name}`, template)
  },

  // Delete template
  deleteTemplate(name: string): Promise<ApiResponse> {
    return request.delete(`/templates/${name}`)
  },

  // Preview template
  previewTemplate(template: Template, data: any): Promise<ApiResponse<{ content: string }>> {
    return request.post('/templates/preview', { template, data })
  },
}

// Silences API
export const silencesApi = {
  // Get all silences
  getSilences(): Promise<ApiResponse<SilenceRule[]>> {
    return request.get('/silences')
  },

  // Create silence
  createSilence(silence: SilenceRule): Promise<ApiResponse> {
    return request.post('/silences', silence)
  },

  // Delete silence
  deleteSilence(name: string): Promise<ApiResponse> {
    return request.delete(`/silences/${name}`)
  },
}

// Inhibit Rules API
export const inhibitRulesApi = {
  // Get all inhibit rules
  getInhibitRules(): Promise<ApiResponse<InhibitRule[]>> {
    return request.get('/inhibit-rules')
  },

  // Create inhibit rule
  createInhibitRule(rule: InhibitRule): Promise<ApiResponse> {
    return request.post('/inhibit-rules', rule)
  },

  // Delete inhibit rule
  deleteInhibitRule(id: string): Promise<ApiResponse> {
    return request.delete(`/inhibit-rules/${id}`)
  },
}

// Health API
export const healthApi = {
  // Health check
  healthCheck(): Promise<ApiResponse> {
    return request.get('/healthz')
  },

  // Ready check
  readyCheck(): Promise<ApiResponse> {
    return request.get('/readyz')
  },
}
