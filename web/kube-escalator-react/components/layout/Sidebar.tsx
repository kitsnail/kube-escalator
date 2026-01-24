'use client';

import { LayoutDashboard, Bell, Link as LinkIcon, MessageSquare, FileText, CircleX, AlertTriangle, BarChart3, Monitor } from 'lucide-react';
import { SidebarNav } from '@/components/layout/SidebarNav';
import { SidebarFooter } from '@/components/layout/SidebarFooter';
import { useUIStore } from '@/lib/stores/ui-store';

const navItems = [
  { title: 'Dashboard', href: '/dashboard', icon: <LayoutDashboard className="h-4 w-4" /> },
  { title: 'Alert History', href: '/alerts', icon: <Bell className="h-4 w-4" /> },
  { title: 'Routes', href: '/config/routes', group: 'Configuration', icon: <LinkIcon className="h-4 w-4" /> },
  { title: 'Receivers', href: '/config/receivers', group: 'Configuration', icon: <MessageSquare className="h-4 w-4" /> },
  { title: 'Templates', href: '/config/templates', group: 'Configuration', icon: <FileText className="h-4 w-4" /> },
  { title: 'Silences', href: '/silences', group: 'Advanced', icon: <CircleX className="h-4 w-4" /> },
  { title: 'Inhibit Rules', href: '/inhibit-rules', group: 'Advanced', icon: <AlertTriangle className="h-4 w-4" /> },
  { title: 'Statistics', href: '/statistics', group: 'Advanced', icon: <BarChart3 className="h-4 w-4" /> },
];

export function Sidebar() {
  const { sidebarCollapsed } = useUIStore();

  return (
    <aside
      className={`flex flex-col border-r bg-card shadow-sm transition-all duration-300 ${
        sidebarCollapsed ? 'w-16' : 'w-60'
      }`}
    >
      <div className="flex h-full flex-col">
        <div className="flex-1 cncf-scrollbar">
          <SidebarNav items={navItems} />
        </div>
        <SidebarFooter collapsed={sidebarCollapsed} />
      </div>
    </aside>
  );
}
