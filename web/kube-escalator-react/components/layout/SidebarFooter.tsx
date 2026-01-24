'use client';

import { Monitor } from 'lucide-react';

interface SidebarFooterProps {
  collapsed?: boolean;
}

export function SidebarFooter({ collapsed = false }: SidebarFooterProps) {
  return (
    <div className="border-t bg-background-tertiary p-3">
      {!collapsed ? (
        <div className="flex items-center justify-between">
          <div className="flex items-center gap-2 text-xs">
            <Monitor className="h-3 w-3 text-primary" />
            <span className="text-foreground/50 font-medium">Version</span>
          </div>
          <span className="text-xs font-mono font-semibold text-primary">v0.1.0</span>
        </div>
      ) : (
        <div className="flex justify-center">
          <Monitor className="h-3 w-3 text-primary" />
        </div>
      )}
    </div>
  );
}
