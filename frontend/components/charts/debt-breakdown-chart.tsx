"use client";

import { PieChart, Pie, Cell, Tooltip, Legend, ResponsiveContainer } from "recharts";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Skeleton } from "@/components/ui/skeleton";
import { formatCurrency } from "@/lib/utils";
import type { AccountSummary } from "@/lib/types";

const COLORS = ["#3b82f6", "#ef4444", "#f59e0b", "#22c55e", "#8b5cf6", "#ec4899", "#06b6d4"];

interface DebtBreakdownChartProps {
  accounts?: AccountSummary[];
  isLoading: boolean;
}

export function DebtBreakdownChart({ accounts, isLoading }: DebtBreakdownChartProps) {
  if (isLoading) {
    return (
      <Card>
        <CardHeader>
          <CardTitle className="text-base">Debt Breakdown</CardTitle>
        </CardHeader>
        <CardContent>
          <Skeleton className="h-[280px] w-full" />
        </CardContent>
      </Card>
    );
  }

  const data = (accounts ?? [])
    .filter((a) => a.current_balance > 0)
    .map((a) => ({
      name: a.name.length > 20 ? a.name.substring(0, 18) + "…" : a.name,
      value: a.current_balance,
    }));

  return (
    <Card>
      <CardHeader>
        <CardTitle className="text-base">Debt Breakdown</CardTitle>
      </CardHeader>
      <CardContent>
        <ResponsiveContainer width="100%" height={280}>
          <PieChart>
            <Pie
              data={data}
              cx="50%"
              cy="50%"
              innerRadius={60}
              outerRadius={100}
              paddingAngle={3}
              dataKey="value"
            >
              {data.map((_, index) => (
                <Cell key={`cell-${index}`} fill={COLORS[index % COLORS.length]} />
              ))}
            </Pie>
            <Tooltip
              formatter={(value: number) => [formatCurrency(value), "Balance"]}
              contentStyle={{
                borderRadius: "8px",
                border: "1px solid hsl(var(--border))",
              }}
            />
            <Legend
              formatter={(value) => <span className="text-xs">{value}</span>}
            />
          </PieChart>
        </ResponsiveContainer>
      </CardContent>
    </Card>
  );
}
