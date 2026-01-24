'use client';

import { useState, useEffect } from 'react';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { Plus } from 'lucide-react';
import { useRoutes } from '@/lib/api/routes';
import type { Route } from '@/types';

export default function RoutesPage() {
  const { routes, loading, refresh } = useRoutes();

  useEffect(() => {
    refresh();
  }, []);

  return (
    <div className="space-y-6 p-6">
      {/* Page Header */}
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-bold text-foreground">Routes Configuration</h1>
          <p className="text-base text-foreground/70">
            Manage alert routing and escalation rules
          </p>
        </div>
        <Button>
          <Plus className="mr-2 h-4 w-4" />
          Add Route
        </Button>
      </div>

      {/* Routes Table */}
      <Card>
        <CardHeader>
          <CardTitle>Routes ({routes.length})</CardTitle>
        </CardHeader>
        <CardContent>
          {loading ? (
            <div className="flex items-center justify-center py-12">
              <div className="text-center text-foreground/60">Loading...</div>
            </div>
          ) : routes.length === 0 ? (
            <div className="flex flex-col items-center justify-center py-16">
              <Plus className="h-16 w-16 text-foreground/20 mb-4" />
              <p className="text-lg text-foreground/60">No routes configured</p>
              <p className="text-sm text-foreground/40 mt-2">
                Create your first route to start managing alerts
              </p>
            </div>
          ) : (
            <div className="divide-y">
              {routes.map((route: Route) => (
                <div
                  key={route.name}
                  className="flex items-center justify-between px-6 py-4 transition-colors hover:bg-background-tertiary"
                >
                  <div className="flex items-center gap-4 flex-1">
                    <div>
                      <div className="font-semibold text-foreground">{route.name}</div>
                      <div className="text-sm text-foreground/60">
                        Receiver: {route.receiver}
                      </div>
                    </div>
                    <div className="flex gap-2">
                      <Badge variant="outline">
                        {route.matchers.length} matcher{route.matchers.length !== 1 ? 's' : ''}
                      </Badge>
                      {route.escalations && route.escalations.length > 0 && (
                        <Badge variant="outline">
                          {route.escalations.length} escalation{route.escalations.length !== 1 ? 's' : ''}
                        </Badge>
                      )}
                    </div>
                  </div>
                  <div className="flex gap-2">
                    <Button variant="outline" size="sm">
                      Edit
                    </Button>
                    <Button variant="ghost" size="sm">
                      Delete
                    </Button>
                  </div>
                </div>
              ))}
            </div>
          )}
        </CardContent>
      </Card>
    </div>
  );
}
