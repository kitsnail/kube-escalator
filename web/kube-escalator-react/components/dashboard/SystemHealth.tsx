'use client';

import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Badge } from '@/components/ui/badge';
import { Check, FileCheck, MessageSquare, Server } from 'lucide-react';

interface HealthItem {
  label: string;
  status: 'healthy' | 'warning' | 'unhealthy';
  icon: React.ReactNode;
}

export function SystemHealth() {
  const healthItems: HealthItem[] = [
    { label: 'Backend Service', status: 'healthy', icon: <Server className="h-4 w-4" /> },
    { label: 'Configuration', status: 'healthy', icon: <FileCheck className="h-4 w-4" /> },
    { label: 'Notifiers', status: 'warning', icon: <MessageSquare className="h-4 w-4" /> },
    { label: 'Kubernetes API', status: 'healthy', icon: <Check className="h-4 w-4" /> },
  ];

  const getStatusBadge = (status: HealthItem['status']) => {
    switch (status) {
      case 'healthy':
        return <Badge variant="outline" className="text-success border-success bg-success/10">Healthy</Badge>;
      case 'warning':
        return <Badge variant="outline" className="text-warning border-warning bg-warning/10">Partial</Badge>;
      case 'unhealthy':
        return <Badge variant="destructive">Unhealthy</Badge>;
    }
  };

  return (
    <Card>
      <CardHeader>
        <CardTitle className="flex items-center gap-2 text-lg">
          <Server className="h-5 w-5 text-primary" />
          System Health
        </CardTitle>
      </CardHeader>
      <CardContent>
        <div className="space-y-3">
          {healthItems.map((item, index) => (
            <div
              key={index}
              className="flex items-center justify-between rounded-md bg-background-tertiary px-4 py-3 transition-colors hover:bg-background-tertiary/80"
            >
              <div className="flex items-center gap-3">
                <span className="text-primary">{item.icon}</span>
                <span className="text-sm font-medium">{item.label}</span>
              </div>
              {getStatusBadge(item.status)}
            </div>
          ))}
        </div>
      </CardContent>
    </Card>
  );
}
