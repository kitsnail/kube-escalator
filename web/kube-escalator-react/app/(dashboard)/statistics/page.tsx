'use client';

import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { AlertTrendsChart } from '@/components/statistics/AlertTrendsChart';
import { PieChart, Pie, Cell, ResponsiveContainer, Legend, Tooltip } from 'recharts';
import { BarChart, Bar, XAxis, YAxis, CartesianGrid, ResponsiveContainer as BarResponsiveContainer } from 'recharts';

export default function StatisticsPage() {
  // Mock trend data
  const trendData = [
    { timestamp: new Date(Date.now() - 86400000 * 7).toISOString(), firing: 15, resolved: 12 },
    { timestamp: new Date(Date.now() - 86400000 * 6).toISOString(), firing: 18, resolved: 10 },
    { timestamp: new Date(Date.now() - 86400000 * 5).toISOString(), firing: 12, resolved: 15 },
    { timestamp: new Date(Date.now() - 86400000 * 4).toISOString(), firing: 8, resolved: 20 },
    { timestamp: new Date(Date.now() - 86400000 * 3).toISOString(), firing: 25, resolved: 8 },
    { timestamp: new Date(Date.now() - 86400000 * 2).toISOString(), firing: 20, resolved: 12 },
    { timestamp: new Date(Date.now() - 86400000).toISOString(), firing: 5, resolved: 37 },
    { timestamp: new Date().toISOString(), firing: 5, resolved: 37 },
  ];

  // Severity distribution data
  const severityData = [
    { name: 'Critical', value: 12, color: '#F5222D' },
    { name: 'Warning', value: 28, color: '#FAAD14' },
    { name: 'Info', value: 52, color: '#1890FF' },
  ];

  // Receiver performance data
  const receiverData = [
    { name: 'Slack', sent: 120, failed: 3 },
    { name: 'Webhook', sent: 85, failed: 8 },
    { name: 'Email', sent: 65, failed: 2 },
  ];

  const RADIAN = Math.PI / 180;
  const renderCustomizedLabel = ({
    cx, cy, midAngle, innerRadius, outerRadius, percent,
  }: any) => {
    const radius = innerRadius + (outerRadius - innerRadius) * 0.5;
    const x = cx + radius * Math.cos(-midAngle * RADIAN);
    const y = cy + radius * Math.sin(-midAngle * RADIAN);

    return (
      <text
        x={x}
        y={y}
        fill="var(--foreground)"
        textAnchor={x > cx ? 'start' : 'end'}
        dominantBaseline="central"
        fontSize={12}
      >
        {`${(percent * 100).toFixed(0)}%`}
      </text>
    );
  };

  return (
    <div className="space-y-6 p-6">
      {/* Page Header */}
      <div>
        <h1 className="text-2xl font-bold text-foreground">Statistics</h1>
        <p className="text-base text-foreground/70">
          Analyze alert patterns and system performance
        </p>
      </div>

      {/* Alert Trends */}
      <Card>
        <CardHeader>
          <CardTitle>Alert Trends (Last 7 Days)</CardTitle>
        </CardHeader>
        <CardContent>
          <AlertTrendsChart data={trendData} />
        </CardContent>
      </Card>

      {/* Charts Row */}
      <div className="grid grid-cols-1 gap-6 md:grid-cols-2">
        {/* Severity Distribution */}
        <Card>
          <CardHeader>
            <CardTitle>Severity Distribution</CardTitle>
          </CardHeader>
          <CardContent>
            <ResponsiveContainer width="100%" height={300}>
              <PieChart>
                <Pie
                  data={severityData}
                  cx="50%"
                  cy="50%"
                  labelLine={false}
                  label={renderCustomizedLabel}
                  outerRadius={80}
                  fill="#8884d8"
                  dataKey="value"
                >
                  {severityData.map((entry, index) => (
                    <Cell key={`cell-${index}`} fill={entry.color} />
                  ))}
                </Pie>
                <Tooltip
                  contentStyle={{
                    backgroundColor: 'var(--background)',
                    border: '1px solid var(--border)',
                    borderRadius: 'var(--radius-base)',
                    color: 'var(--foreground)',
                  }}
                />
                <Legend
                  wrapperStyle={{ fontSize: '12px', color: 'var(--foreground/80)' }}
                />
              </PieChart>
            </ResponsiveContainer>
          </CardContent>
        </Card>

        {/* Receiver Performance */}
        <Card>
          <CardHeader>
            <CardTitle>Receiver Performance</CardTitle>
          </CardHeader>
          <CardContent>
            <BarResponsiveContainer width="100%" height={300}>
              <BarChart data={receiverData}>
                <CartesianGrid strokeDasharray="3 3" className="stroke-neutral-30" />
                <XAxis dataKey="name" className="text-xs fill-foreground/60" />
                <YAxis className="text-xs fill-foreground/60" />
                <Tooltip
                  contentStyle={{
                    backgroundColor: 'var(--background)',
                    border: '1px solid var(--border)',
                    borderRadius: 'var(--radius-base)',
                    color: 'var(--foreground)',
                  }}
                />
                <Legend
                  wrapperStyle={{ fontSize: '12px', color: 'var(--foreground/80)' }}
                />
                <Bar dataKey="sent" fill="#426DA9" name="Sent" />
                <Bar dataKey="failed" fill="#F5222D" name="Failed" />
              </BarChart>
            </BarResponsiveContainer>
          </CardContent>
        </Card>
      </div>
    </div>
  );
}
