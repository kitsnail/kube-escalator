// Alert Types
export interface Alert {
  status: string
  labels: Record<string, string>
  annotations: Record<string, string>
  startsAt: string
  endsAt: string
  generatorURL: string
  fingerprint?: string
}

export interface AlertMessage {
  receiver: string
  status: string
  alerts: Alert[]
  groupLabels: Record<string, string>
  commonLabels: Record<string, string>
  commonAnnotations: Record<string, string>
  externalURL: string
}

// Config Types
export interface Matcher {
  key: string
  operator: string
  value: string
}

export interface Escalation {
  level: number
  after: string
  receiver: string
}

export interface Route {
  name: string
  matchers: Matcher[]
  receiver: string
  groupBy?: string[]
  groupWait?: string
  groupInterval?: string
  repeatInterval?: string
  escalations?: Escalation[]
}

export interface Receiver {
  name: string
  type: string
  webhookURL?: string
  template: string
  atAll?: boolean
  atUsers?: string[]
}

export interface Template {
  name: string
  content: string
}

export interface SilenceRule {
  name: string
  matchers: Matcher[]
  startTime: string
  endTime: string
  comment: string
}

export interface InhibitRule {
  sourceMatchers: Matcher[]
  targetMatchers: Matcher[]
  equal: string[]
}

export interface Config {
  routes: Route[]
  receivers: Receiver[]
  templates: Template[]
  silences?: SilenceRule[]
  inhibitRules?: InhibitRule[]
}

// Statistics Types
export interface AlertStats {
  total: number
  firing: number
  resolved: number
  bySeverity: Record<string, number>
}

// API Response Types
export interface ApiResponse<T = any> {
  status: string
  message?: string
  data?: T
}
