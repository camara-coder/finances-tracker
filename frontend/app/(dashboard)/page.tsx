"use client";

import { DashboardShell } from "@/components/layout/dashboard-shell";
import { SummaryCardsRow } from "@/components/dashboard/summary-cards-row";
import { BalanceOverTimeChart } from "@/components/charts/balance-over-time-chart";
import { DebtBreakdownChart } from "@/components/charts/debt-breakdown-chart";
import { DebtList } from "@/components/debt/debt-list";
import { RecentTransactions } from "@/components/dashboard/recent-transactions";
import { useAnalyticsDashboard } from "@/hooks/use-analytics";
import { useDebts } from "@/hooks/use-debts";
import { useTransactions } from "@/hooks/use-transactions";

export default function DashboardPage() {
  const { data: analytics, isLoading: analyticsLoading } = useAnalyticsDashboard();
  const { data: debts, isLoading: debtsLoading } = useDebts();
  const { data: transactions, isLoading: txLoading } = useTransactions(10);

  return (
    <DashboardShell>
      <div className="space-y-6">
        <div>
          <h2 className="text-2xl font-bold tracking-tight">Dashboard</h2>
          <p className="text-muted-foreground">Your debt repayment overview</p>
        </div>

        {/* Summary Cards */}
        <SummaryCardsRow data={analytics} isLoading={analyticsLoading} />

        {/* Charts Row */}
        <div className="grid gap-4 grid-cols-1 lg:grid-cols-3">
          <div className="lg:col-span-2">
            <BalanceOverTimeChart
              data={analytics?.chart_data}
              isLoading={analyticsLoading}
            />
          </div>
          <div>
            <DebtBreakdownChart
              accounts={analytics?.account_summaries}
              isLoading={analyticsLoading}
            />
          </div>
        </div>

        {/* Debt Cards */}
        <div>
          <h3 className="text-lg font-semibold mb-3">Your Accounts</h3>
          <DebtList accounts={debts} isLoading={debtsLoading} />
        </div>

        {/* Recent Transactions */}
        <RecentTransactions transactions={transactions} isLoading={txLoading} />
      </div>
    </DashboardShell>
  );
}
