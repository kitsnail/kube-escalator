'use client';

import { useEffect } from 'react';
import { Bell, CircleX, CircleCheck, Link as LinkIcon } from 'lucide-react';
import { StatCard } from '@/components/dashboard/StatCard';
import { RecentAlerts } from '@/components/dashboard/RecentAlerts';
import { SystemHealth } from '@/components/dashboard/SystemHealth';
import { QuickActions } from '@/components/dashboard/QuickActions';
import { useConfigStore } from '@/lib/stores/config-store';
import { useUIStore } from '@/lib/stores/ui-store';

export default function DashboardPage() {
  const { config } = useConfigStore();
  const { updateAlertsCount } = useUIStore();

  // Update active alerts count from config
  useEffect(() => {
    if (config) {
      updateAlertsCount(5); // Mock value, should come from API
    }
  }, [config, updateAlertsCount]);

  // Mock recent alerts data
  const recentAlerts = [
    {
      status: 'firing' as const,
      labels: {
        alertname: 'HighCPU',
        severity: 'critical',
        instance: 'node-1',
      },
      annotations: {
        summary: 'CPU usage above 90%',
      },
      startsAt: new Date().toISOString(),
      endsAt: '',
      generatorURL: '',
    },
    {
      status: 'firing' as const,
      labels: {
        alertname: 'DiskFull',
        severity: 'warning',
        instance: 'node-2',
      },
      annotations: {
        summary: 'Disk usage above 80%',
      },
      startsAt: new Date(Date.now() - 3600000).toISOString(),
      endsAt: '',
      generatorURL: '',
    },
    {
      status: 'resolved' as const,
      labels: {
        alertname: 'HighMemory',
        severity: 'info',
        instance: 'node-3',
      },
      annotations: {
        summary: 'Memory usage spike',
      },
      startsAt: new Date(Date.now() - 7200000).toISOString(),
      endsAt: new Date(Date.now() - 3600000).toISOString(),
      generatorURL: '',
    },
  ];

  return (
    <div className="space-y-6 p-6">
      {/* Page Header */}
      <div>
        <h1 className="text-2xl font-bold text-foreground">Dashboard Overview</h1>
        <p className="text-base text-foreground/70">
          Monitor your Kubernetes alert escalation system
        </p>
      </div>

      {/* Stats Cards */}
      <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <StatCard
          title="Total Alerts"
          value={42}
          subtitle="+12 today"
          icon={Bell}
          variant="primary"
        />
        <StatCard
          title="Firing"
          value={5}
          subtitle="Needs attention"
          icon={CircleX}
          variant="error"
        />
        <StatCard
          title="Resolved"
          value={37}
          subtitle="+5 this hour"
          icon={CircleCheck}
          variant="success"
        />
        <StatCard
          title="Active Routes"
          value={config?.routes.length || 0}
          subtitle={`${config?.receivers.length || 0} receivers`}
          icon={LinkIcon}
          variant="k8s"
        />
      </div>

      {/* Content Row */}
      <div className="grid grid-cols-1 gap-6 lg:grid-cols-3">
        {/* Recent Alerts */}
        <div className="lg:col-span-2">
          <RecentAlerts alerts={recentAlerts} />
        </div>

        {/* Side Column */}
        <div className="space-y-6">
          <SystemHealth />
          <QuickActions />
        </div>
      </div>
    </div>
  );
}
