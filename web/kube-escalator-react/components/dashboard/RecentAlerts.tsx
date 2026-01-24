'use client';

import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Bell, ArrowRight, AlertTriangle } from 'lucide-react';
import Link from 'next/link';
import type { Alert } from '@/types';
import { formatDistanceToNow } from 'date-fns';

interface RecentAlertsProps {
  alerts: Alert[];
  loading?: boolean;
}

export function RecentAlerts({ alerts, loading }: RecentAlertsProps) {
  const getSeverityVariant = (severity?: string): 'destructive' | 'secondary' | 'default' => {
    switch (severity) {
      case 'critical':
        return 'destructive';
      case 'warning':
        return 'secondary';
      default:
        return 'default';
    }
  };

  const getStatusVariant = (status: string): 'destructive' | 'default' => {
    return status === 'firing' ? 'destructive' : 'default';
  };

  if (loading) {
    return (
      <Card>
        <CardContent className="flex items-center justify-center py-12">
          <div className="text-center">
            <Bell className="mx-auto h-8 w-8 animate-pulse text-foreground/40" />
            <p className="mt-4 text-sm text-foreground/60">Loading alerts...</p>
          </div>
        </CardContent>
      </Card>
    );
  }

  return (
    <Card>
      <CardHeader>
        <div className="flex items-center justify-between">
          <CardTitle className="flex items-center gap-2 text-lg">
            <Bell className="h-5 w-5 text-primary" />
            Recent Alerts
          </CardTitle>
          <Button variant="link" asChild>
            <Link href="/alerts">
              View All
              <ArrowRight className="ml-1 h-4 w-4" />
            </Link>
          </Button>
        </div>
      </CardHeader>
      <CardContent>
        {alerts.length === 0 ? (
          <div className="py-8 text-center text-foreground/60">
            <AlertTriangle className="mx-auto h-12 w-12 mb-4 text-foreground/30" />
            <p className="text-sm">No recent alerts</p>
          </div>
        ) : (
          <div className="space-y-3">
            {alerts.slice(0, 5).map((alert) => (
              <div
                key={alert.fingerprint || `${alert.labels.alertname}-${alert.startsAt}`}
                className="flex items-center justify-between rounded-lg bg-background-tertiary px-4 py-3"
              >
                <div className="flex items-center gap-3">
                  <AlertTriangle className="h-4 w-4 text-warning" />
                  <div>
                    <div className="font-medium text-foreground">
                      {alert.labels.alertname}
                    </div>
                    <div className="text-xs text-foreground/60 font-mono">
                      {alert.labels.instance}
                    </div>
                  </div>
                </div>
                <div className="flex items-center gap-2">
                  <Badge variant={getSeverityVariant(alert.labels.severity)}>
                    {alert.labels.severity?.toUpperCase()}
                  </Badge>
                  <Badge variant={getStatusVariant(alert.status)}>
                    {alert.status.toUpperCase()}
                  </Badge>
                </div>
              </div>
            ))}
          </div>
        )}
      </CardContent>
    </Card>
  );
}
