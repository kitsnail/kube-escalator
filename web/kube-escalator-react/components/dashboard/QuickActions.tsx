'use client';

import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Link, Route, RefreshCw as Refresh, BarChart3 } from 'lucide-react';
import { useConfigStore } from '@/lib/stores/config-store';

export function QuickActions() {
  const { reloadConfig } = useConfigStore();

  return (
    <Card>
      <CardHeader>
        <CardTitle className="flex items-center gap-2 text-lg">
          <BarChart3 className="h-5 w-5 text-primary" />
          Quick Actions
        </CardTitle>
      </CardHeader>
      <CardContent>
        <div className="space-y-3">
          <Button asChild className="w-full" variant="default">
            <Link href="/config/routes">
              <Route className="mr-2 h-4 w-4" />
              Configure Routes
            </Link>
          </Button>
          <Button
            onClick={reloadConfig}
            className="w-full"
            variant="outline"
          >
            <Refresh className="mr-2 h-4 w-4" />
            Reload Configuration
          </Button>
          <Button asChild className="w-full" variant="outline">
            <Link href="/statistics">
              <BarChart3 className="mr-2 h-4 w-4" />
              View Statistics
            </Link>
          </Button>
        </div>
      </CardContent>
    </Card>
  );
}
