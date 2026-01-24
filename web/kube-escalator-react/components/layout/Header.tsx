'use client';

import { Bell, Settings, Menu } from 'lucide-react';
import { useUIStore } from '@/lib/stores/ui-store';

export function Header() {
  const { sidebarCollapsed, toggleSidebar } = useUIStore();

  return (
    <header className="flex items-center justify-between border-b bg-card px-6 py-3">
      <div className="flex items-center gap-4">
        <button
          onClick={toggleSidebar}
          className="rounded-md p-2 hover:bg-background-tertiary transition-colors"
        >
          <Menu className="h-5 w-5" />
        </button>
        <div className="flex items-center gap-2">
          <div className="h-8 w-8 rounded bg-primary/10 flex items-center justify-center">
            <span className="text-sm font-bold text-primary">KE</span>
          </div>
          <h1 className="text-lg font-semibold">Kube Escalator</h1>
        </div>
      </div>
      <div className="flex items-center gap-2">
        <button className="rounded-md p-2 hover:bg-background-tertiary transition-colors relative">
          <Bell className="h-5 w-5" />
          <span className="absolute right-1 top-1 h-2 w-2 rounded-full bg-destructive" />
        </button>
        <button className="rounded-md p-2 hover:bg-background-tertiary transition-colors">
          <Settings className="h-5 w-5" />
        </button>
      </div>
    </header>
  );
}
