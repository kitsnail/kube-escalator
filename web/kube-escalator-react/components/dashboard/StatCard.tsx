import { Card } from '@/components/ui/card';
import { cn } from '@/lib/utils';
import { LucideIcon } from 'lucide-react';

interface StatCardProps {
  title: string;
  value: number | string;
  subtitle?: string;
  icon: LucideIcon;
  variant: 'primary' | 'success' | 'error' | 'k8s';
  className?: string;
}

const gradientClasses = {
  primary: 'cncf-gradient-primary',
  success: 'cncf-gradient-success',
  error: 'cncf-gradient-error',
  k8s: 'cncf-gradient-k8s',
};

export function StatCard({ title, value, subtitle, icon: Icon, variant, className }: StatCardProps) {
  return (
    <Card className={cn('transition-all duration-300 hover:shadow-lg hover:-translate-y-1', className)}>
      <div className="flex items-center gap-4 p-4">
        <div className={cn('flex h-14 w-14 items-center justify-center rounded-lg text-white', gradientClasses[variant])}>
          <Icon className="h-7 w-7" />
        </div>
        <div className="flex-1">
          <div className="text-3xl font-bold text-foreground">{value}</div>
          <div className="text-sm font-medium text-foreground/70">{title}</div>
          {subtitle && (
            <div className="text-xs text-foreground/50 mt-0.5">{subtitle}</div>
          )}
        </div>
      </div>
    </Card>
  );
}
