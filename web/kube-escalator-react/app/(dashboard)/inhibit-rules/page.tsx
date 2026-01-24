'use client';

import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Plus, AlertTriangle } from 'lucide-react';
import { useInhibitRules } from '@/lib/api/inhibit-rules';

export default function InhibitRulesPage() {
  const { inhibitRules, loading, refresh } = useInhibitRules();

  return (
    <div className="space-y-6 p-6">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-bold text-foreground">Inhibit Rules</h1>
          <p className="text-base text-foreground/70">
            Define suppression rules for alerts
          </p>
        </div>
        <Button>
          <Plus className="mr-2 h-4 w-4" />
          Add Rule
        </Button>
      </div>

      <Card>
        <CardHeader>
          <CardTitle>Inhibit Rules ({inhibitRules.length})</CardTitle>
        </CardHeader>
        <CardContent>
          {loading ? (
            <div className="flex items-center justify-center py-12 text-foreground/60">
              Loading...
            </div>
          ) : inhibitRules.length === 0 ? (
            <div className="flex flex-col items-center justify-center py-16">
              <AlertTriangle className="h-16 w-16 text-foreground/20 mb-4" />
              <p className="text-lg text-foreground/60">No inhibit rules configured</p>
            </div>
          ) : (
            <div className="divide-y">
              {inhibitRules.map((rule) => (
                <div
                  key={rule.id || Math.random().toString()}
                  className="flex items-center justify-between px-6 py-4 hover:bg-background-tertiary"
                >
                  <div>
                    <div className="font-semibold text-foreground">
                      {rule.sourceMatchers.length} source → {rule.targetMatchers.length} target
                    </div>
                    <div className="text-sm text-foreground/60">
                      {rule.equal.join(', ')}
                    </div>
                  </div>
                  <Button variant="ghost" size="sm">Delete</Button>
                </div>
              ))}
            </div>
          )}
        </CardContent>
      </Card>
    </div>
  );
}
