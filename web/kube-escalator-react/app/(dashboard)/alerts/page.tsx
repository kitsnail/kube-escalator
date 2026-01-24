'use client';

import { useState, useEffect } from 'react';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import { Badge } from '@/components/ui/badge';
import { RefreshCw, Search, RotateCcw, VolumeX } from 'lucide-react';
import { useAlertStore } from '@/lib/stores/alert-store';
import type { Alert, AlertFilters } from '@/types';
import { formatDistanceToNow } from 'date-fns';

export default function AlertsPage() {
  const { alerts, loading, filters, pagination, fetchAlerts, setFilters, setPagination } = useAlertStore();

  const [searchInput, setSearchInput] = useState(filters.alertname || '');

  useEffect(() => {
    fetchAlerts();
  }, [filters, pagination.page, pagination.size]);

  const handleFilter = () => {
    setFilters({ ...filters, alertname: searchInput });
  };

  const handleReset = () => {
    setSearchInput('');
    setFilters({} as AlertFilters);
    setPagination({ page: 1, size: 20, total: 0 });
  };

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

  const [expandedAlert, setExpandedAlert] = useState<string | null>(null);

  const toggleExpand = (id: string) => {
    setExpandedAlert(expandedAlert === id ? null : id);
  };

  return (
    <div className="space-y-6 p-6">
      {/* Page Header */}
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-bold text-foreground">Alert History</h1>
          <p className="text-base text-foreground/70">
            View and manage all alerts from your monitoring system
          </p>
        </div>
        <Button onClick={fetchAlerts}>
          <RefreshCw className="mr-2 h-4 w-4" />
          Refresh
        </Button>
      </div>

      {/* Filters Card */}
      <Card>
        <CardContent className="pt-6">
          <div className="flex flex-wrap items-center gap-4">
            <div className="flex items-center gap-2">
              <span className="text-sm font-medium">Status:</span>
              <Select
                value={filters.status}
                onValueChange={(value) => setFilters({ ...filters, status: value })}
              >
                <SelectTrigger className="w-[140px]">
                  <SelectValue placeholder="All" />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="">All</SelectItem>
                  <SelectItem value="firing">Firing</SelectItem>
                  <SelectItem value="resolved">Resolved</SelectItem>
                </SelectContent>
              </Select>
            </div>

            <div className="flex items-center gap-2">
              <span className="text-sm font-medium">Severity:</span>
              <Select
                value={filters.severity}
                onValueChange={(value) => setFilters({ ...filters, severity: value })}
              >
                <SelectTrigger className="w-[140px]">
                  <SelectValue placeholder="All" />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="">All</SelectItem>
                  <SelectItem value="critical">Critical</SelectItem>
                  <SelectItem value="warning">Warning</SelectItem>
                  <SelectItem value="info">Info</SelectItem>
                </SelectContent>
              </Select>
            </div>

            <div className="flex-1 min-w-[200px]">
              <Input
                placeholder="Search alert name..."
                value={searchInput}
                onChange={(e) => setSearchInput(e.target.value)}
                onKeyDown={(e) => e.key === 'Enter' && handleFilter()}
              />
            </div>

            <Button variant="outline" onClick={handleFilter}>
              <Search className="mr-2 h-4 w-4" />
              Search
            </Button>
            <Button variant="ghost" onClick={handleReset}>
              <RotateCcw className="mr-2 h-4 w-4" />
              Reset
            </Button>
          </div>
        </CardContent>
      </Card>

      {/* Alerts Table */}
      <Card>
        <CardContent className="p-0">
          {loading ? (
            <div className="flex items-center justify-center py-12">
              <RefreshCw className="h-8 w-8 animate-spin text-foreground/40" />
            </div>
          ) : alerts.length === 0 ? (
            <div className="flex flex-col items-center justify-center py-16">
              <VolumeX className="h-16 w-16 text-foreground/20 mb-4" />
              <p className="text-lg text-foreground/60">No alerts found</p>
              <p className="text-sm text-foreground/40 mt-2">
                Try adjusting your filters or refresh the page
              </p>
            </div>
          ) : (
            <div className="divide-y">
              {alerts.map((alert) => {
                const alertId = alert.fingerprint || `${alert.labels.alertname}-${alert.startsAt}`;
                const isExpanded = expandedAlert === alertId;

                return (
                  <div key={alertId}>
                    <div
                      className="flex items-center justify-between px-6 py-4 transition-colors hover:bg-background-tertiary cursor-pointer"
                      onClick={() => toggleExpand(alertId)}
                    >
                      <div className="flex items-center gap-4 flex-1">
                        <div className="flex items-center gap-2">
                          <Badge variant={getSeverityVariant(alert.labels.severity)}>
                            {alert.labels.severity?.toUpperCase()}
                          </Badge>
                          <span className="font-medium text-foreground">
                            {alert.labels.alertname}
                          </span>
                        </div>
                        <span className="text-xs text-foreground/60 font-mono">
                          {alert.labels.instance}
                        </span>
                      </div>
                      <div className="flex items-center gap-4">
                        <span className="text-xs text-foreground/60 font-mono">
                          {formatDistanceToNow(new Date(alert.startsAt), { addSuffix: true })}
                        </span>
                        <Badge variant={getStatusVariant(alert.status)}>
                          {alert.status.toUpperCase()}
                        </Badge>
                        <Button
                          variant="ghost"
                          size="icon"
                          onClick={(e) => {
                            e.stopPropagation();
                            // Handle silence
                          }}
                        >
                          <VolumeX className="h-4 w-4" />
                        </Button>
                      </div>
                    </div>

                    {/* Expanded Details */}
                    {isExpanded && (
                      <div className="border-t bg-background-tertiary px-6 py-4">
                        <div className="grid grid-cols-1 gap-4 md:grid-cols-2">
                          <div>
                            <h4 className="mb-2 text-sm font-semibold text-foreground">
                              Labels
                            </h4>
                            <div className="flex flex-wrap gap-2">
                              {Object.entries(alert.labels).map(([key, value]) => (
                                <Badge key={key} variant="outline" className="font-mono text-xs">
                                  <span className="font-semibold text-primary">{key}:</span>{' '}
                                  {value}
                                </Badge>
                              ))}
                            </div>
                          </div>
                          <div>
                            <h4 className="mb-2 text-sm font-semibold text-foreground">
                              Annotations
                            </h4>
                            <div className="space-y-2">
                              {Object.entries(alert.annotations).map(([key, value]) => (
                                <div
                                  key={key}
                                  className="rounded bg-background px-3 py-2 text-sm text-foreground/80"
                                >
                                  <span className="font-semibold">{key}:</span> {value}
                                </div>
                              ))}
                            </div>
                          </div>
                        </div>
                      </div>
                    )}
                  </div>
                );
              })}
            </div>
          )}
        </CardContent>
      </Card>

      {/* Pagination - placeholder */}
      {alerts.length > 0 && (
        <div className="flex items-center justify-between px-2 text-sm text-foreground/60">
          <span>
            Showing {alerts.length} of {pagination.total} alerts
          </span>
          <div className="flex gap-2">
            <Button
              variant="outline"
              size="sm"
              disabled={pagination.page === 1}
              onClick={() => setPagination({ ...pagination, page: pagination.page - 1 })}
            >
              Previous
            </Button>
            <span className="flex items-center px-2">
              {pagination.page}
            </span>
            <Button
              variant="outline"
              size="sm"
              disabled={pagination.page * pagination.size >= pagination.total}
              onClick={() => setPagination({ ...pagination, page: pagination.page + 1 })}
            >
              Next
            </Button>
          </div>
        </div>
      )}
    </div>
  );
}
