'use client';

import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Plus, FileText } from 'lucide-react';
import { useTemplates } from '@/lib/api/templates';

export default function TemplatesPage() {
  const { templates, loading, refresh } = useTemplates();

  return (
    <div className="space-y-6 p-6">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-bold text-foreground">Templates</h1>
          <p className="text-base text-foreground/70">
            Manage alert message templates
          </p>
        </div>
        <Button>
          <Plus className="mr-2 h-4 w-4" />
          Add Template
        </Button>
      </div>

      <Card>
        <CardHeader>
          <CardTitle>Templates ({templates.length})</CardTitle>
        </CardHeader>
        <CardContent>
          {loading ? (
            <div className="flex items-center justify-center py-12 text-foreground/60">
              Loading...
            </div>
          ) : templates.length === 0 ? (
            <div className="flex flex-col items-center justify-center py-16">
              <FileText className="h-16 w-16 text-foreground/20 mb-4" />
              <p className="text-lg text-foreground/60">No templates configured</p>
            </div>
          ) : (
            <div className="divide-y">
              {templates.map((template) => (
                <div
                  key={template.name}
                  className="flex items-center justify-between px-6 py-4 hover:bg-background-tertiary"
                >
                  <div className="font-semibold text-foreground">{template.name}</div>
                  <div className="flex gap-2">
                    <Button variant="outline" size="sm">Preview</Button>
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
