'use client';

import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Plus, CircleX } from 'lucide-react';
import { useSilences } from '@/lib/api/silences';

export default function SilencesPage() {
  const { silences, loading, refresh } = useSilences();

  return (
    <div className="space-y-6 p-6">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-bold text-foreground">Silences</h1>
          <p className="text-base text-foreground/70">
            Temporarily suppress alerts
          </p>
        </div>
        <Button>
          <Plus className="mr-2 h-4 w-4" />
          Add Silence
        </Button>
      </div>

      <Card>
        <CardHeader>
          <CardTitle>Silences ({silences.length})</CardTitle>
        </CardHeader>
        <CardContent>
          {loading ? (
            <div className="flex items-center justify-center py-12 text-foreground/60">
              Loading...
            </div>
          ) : silences.length === 0 ? (
            <div className="flex flex-col items-center justify-center py-16">
              <CircleX className="h-16 w-16 text-foreground/20 mb-4" />
              <p className="text-lg text-foreground/60">No active silences</p>
            </div>
          ) : (
            <div className="divide-y">
              {silences.map((silence) => (
                <div
                  key={silence.name}
                  className="flex items-center justify-between px-6 py-4 hover:bg-background-tertiary"
                >
                  <div>
                    <div className="font-semibold text-foreground">{silence.name}</div>
                    <div className="text-sm text-foreground/60">{silence.comment}</div>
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
