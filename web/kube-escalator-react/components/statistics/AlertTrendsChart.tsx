'use client';

import {
  LineChart,
  Line,
  XAxis,
  YAxis,
  CartesianGrid,
  Tooltip,
  ResponsiveContainer,
  Legend,
} from 'recharts';
import { formatDistanceToNow } from 'date-fns';

interface AlertTrendData {
  timestamp: string;
  firing: number;
  resolved: number;
}

interface AlertTrendsChartProps {
  data: AlertTrendData[];
}

export function AlertTrendsChart({ data }: AlertTrendsChartProps) {
  return (
    <ResponsiveContainer width="100%" height={300}>
      <LineChart data={data}>
        <CartesianGrid strokeDasharray="3 3" className="stroke-neutral-30" />
        <XAxis
          dataKey="timestamp"
          tickFormatter={(value) => formatDistanceToNow(new Date(value), { addSuffix: true })}
          className="text-xs fill-foreground/60"
        />
        <YAxis className="text-xs fill-foreground/60" />
        <Tooltip
          contentStyle={{
            backgroundColor: 'var(--background)',
            border: '1px solid var(--border)',
            borderRadius: 'var(--radius-base)',
            color: 'var(--foreground)',
          }}
          labelStyle={{ color: 'var(--foreground)' }}
          formatter={(value: number | undefined) => [value ?? 0, 'Alerts']}
        />
        <Legend
          wrapperStyle={{ fontSize: '12px', color: 'var(--foreground/80)' }}
        />
        <Line
          type="monotone"
          dataKey="firing"
          stroke="#F5222D"
          strokeWidth={2}
          name="Firing"
          dot={{ r: 3 }}
          activeDot={{ r: 5 }}
        />
        <Line
          type="monotone"
          dataKey="resolved"
          stroke="#52C41A"
          strokeWidth={2}
          name="Resolved"
          dot={{ r: 3 }}
          activeDot={{ r: 5 }}
        />
      </LineChart>
    </ResponsiveContainer>
  );
}
