// Alert Types
export interface Alert {
  status: 'firing' | 'resolved' | 'pending';
  labels: Record<string, string>;
  annotations: Record<string, string>;
  startsAt: string;
  endsAt: string;
  generatorURL: string;
  fingerprint?: string;
}

export interface AlertMessage {
  receiver: string;
  status: string;
  alerts: Alert[];
  groupLabels: Record<string, string>;
  commonLabels: Record<string, string>;
  commonAnnotations: Record<string, string>;
  externalURL: string;
}

// Config Types
export interface Matcher {
  key: string;
  operator: '=' | '!=' | '=~' | '!~';
  value: string;
}

export interface Escalation {
  level: number;
  after: string;
  receiver: string;
}

export interface Route {
  name: string;
  matchers: Matcher[];
  receiver: string;
  groupBy?: string[];
  groupWait?: string;
  groupInterval?: string;
  repeatInterval?: string;
  escalations?: Escalation[];
}

export interface Receiver {
  name: string;
  type: 'webhook' | 'slack' | 'email';
  webhookURL?: string;
  template: string;
  atAll?: boolean;
  atUsers?: string[];
}

export interface Template {
  name: string;
  content: string;
}

export interface SilenceRule {
  name: string;
  matchers: Matcher[];
  startTime: string;
  endTime: string;
  comment: string;
}

export interface InhibitRule {
  sourceMatchers: Matcher[];
  targetMatchers: Matcher[];
  equal: string[];
  id?: string;
}

export interface Config {
  routes: Route[];
  receivers: Receiver[];
  templates: Template[];
  silences?: SilenceRule[];
  inhibitRules?: InhibitRule[];
}

// Statistics Types
export interface AlertStats {
  total: number;
  firing: number;
  resolved: number;
  bySeverity: Record<string, number>;
}

export interface AlertTrendData {
  timestamp: string;
  firing: number;
  resolved: number;
}

export interface ReceiverStats {
  name: string;
  sent: number;
  failed: number;
}

// API Response Types
export interface ApiResponse<T = unknown> {
  status: string;
  message?: string;
  data?: T;
}

// Pagination
export interface Pagination {
  page: number;
  size: number;
  total: number;
}

// Filters
export interface AlertFilters {
  status?: string;
  severity?: string;
  alertname?: string;
  instance?: string;
}
