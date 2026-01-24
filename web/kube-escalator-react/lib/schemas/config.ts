import { z } from 'zod';
import type { Config, Route, Receiver, Template } from '@/types';

export const matcherSchema = z.object({
  key: z.string().min(1, 'Key is required'),
  operator: z.enum(['=', '!=', '=~', '!~'], {
    message: 'Invalid operator',
  }),
  value: z.string().min(1, 'Value is required'),
});

export const escalationSchema = z.object({
  level: z.number().int().min(0, 'Level must be non-negative'),
  after: z.string().min(1, 'Duration is required'),
  receiver: z.string().min(1, 'Receiver is required'),
});

export const routeSchema = z.object({
  name: z.string().min(1, 'Name is required'),
  matchers: z.array(matcherSchema),
  receiver: z.string().min(1, 'Receiver is required'),
  groupBy: z.array(z.string()).optional(),
  groupWait: z.string().optional(),
  groupInterval: z.string().optional(),
  repeatInterval: z.string().optional(),
  escalations: z.array(escalationSchema).optional(),
});

export const receiverSchema = z.object({
  name: z.string().min(1, 'Name is required'),
  type: z.enum(['webhook', 'slack', 'email']),
  webhookURL: z.string().url('Invalid URL').optional(),
  template: z.string().min(1, 'Template is required'),
  atAll: z.boolean().optional(),
  atUsers: z.array(z.string()).optional(),
});

export const templateSchema = z.object({
  name: z.string().min(1, 'Name is required'),
  content: z.string().min(1, 'Content is required'),
});

export const silenceSchema = z.object({
  name: z.string().min(1, 'Name is required'),
  matchers: z.array(matcherSchema).min(1, 'At least one matcher is required'),
  startTime: z.string().min(1, 'Start time is required'),
  endTime: z.string().min(1, 'End time is required'),
  comment: z.string().min(1, 'Comment is required'),
});

export const inhibitRuleSchema = z.object({
  sourceMatchers: z.array(matcherSchema).min(1, 'At least one source matcher is required'),
  targetMatchers: z.array(matcherSchema).min(1, 'At least one target matcher is required'),
  equal: z.array(z.string()).min(1, 'At least one equality field is required'),
  id: z.string().optional(),
});

export const configSchema = z.object({
  routes: z.array(routeSchema),
  receivers: z.array(receiverSchema),
  templates: z.array(templateSchema),
  silences: z.array(silenceSchema).optional(),
  inhibitRules: z.array(inhibitRuleSchema).optional(),
});

// Type exports
export type RouteInput = z.infer<typeof routeSchema>;
export type ReceiverInput = z.infer<typeof receiverSchema>;
export type TemplateInput = z.infer<typeof templateSchema>;
export type SilenceInput = z.infer<typeof silenceSchema>;
export type InhibitRuleInput = z.infer<typeof inhibitRuleSchema>;
