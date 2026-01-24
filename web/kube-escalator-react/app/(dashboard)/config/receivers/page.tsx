'use client';

import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Plus, MessageSquare } from 'lucide-react';
import { useReceivers } from '@/lib/api/receivers';

export default function ReceiversPage() {
  const { receivers, loading, refresh } = useReceivers();

  return (
    <div className="space-y-6 p-6">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-bold text-foreground">Receivers</h1>
          <p className="text-base text-foreground/70">
            Configure notification destinations
          </p>
        </div>
        <Button>
          <Plus className="mr-2 h-4 w-4" />
          Add Receiver
        </Button>
      </div>

      <Card>
        <CardHeader>
          <CardTitle>Receivers ({receivers.length})</CardTitle>
        </CardHeader>
        <CardContent>
          {loading ? (
            <div className="flex items-center justify-center py-12 text-foreground/60">
              Loading...
            </div>
          ) : receivers.length === 0 ? (
            <div className="flex flex-col items-center justify-center py-16">
              <MessageSquare className="h-16 w-16 text-foreground/20 mb-4" />
              <p className="text-lg text-foreground/60">No receivers configured</p>
            </div>
          ) : (
            <div className="divide-y">
              {receivers.map((receiver) => (
                <div
                  key={receiver.name}
                  className="flex items-center justify-between px-6 py-4 hover:bg-background-tertiary"
                >
                  <div>
                    <div className="font-semibold text-foreground">{receiver.name}</div>
                    <div className="text-sm text-foreground/60 capitalize">
                      {receiver.type}
                    </div>
                  </div>
                  <div className="flex gap-2">
                    <Button variant="outline" size="sm">Test</Button>
                    <Button variant="ghost" size="sm">Delete</Button>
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
