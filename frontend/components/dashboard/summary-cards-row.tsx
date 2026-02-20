"use client";

import { SummaryCard, SummaryCardSkeleton } from "./summary-card";
import { formatCurrency, formatPercent, formatDate } from "@/lib/utils";
import type { DashboardAnalytics } from "@/lib/types";
import { DollarSign, TrendingDown, Target, Calendar } from "lucide-react";

interface SummaryCardsRowProps {
  data?: DashboardAnalytics;
  isLoading: boolean;
}

export function SummaryCardsRow({ data, isLoading }: SummaryCardsRowProps) {
  if (isLoading) {
    return (
      <div className="grid gap-4 grid-cols-2 lg:grid-cols-4">
        {Array.from({ length: 4 }).map((_, i) => <SummaryCardSkeleton key={i} />)}
      </div>
    );
  }

  return (
    <div className="grid gap-4 grid-cols-2 lg:grid-cols-4">
      <SummaryCard
        title="Total Remaining"
        value={data ? formatCurrency(data.total_debt_remaining) : "$0"}
        subtext="across all accounts"
        icon={DollarSign}
        trend="neutral"
      />
      <SummaryCard
        title="Total Paid"
        value={data ? formatCurrency(data.total_paid) : "$0"}
        subtext="from original balances"
        icon={TrendingDown}
        trend="up"
      />
      <SummaryCard
        title="Progress"
        value={data ? formatPercent(data.progress_percent) : "0%"}
        subtext={`${data ? formatPercent(100 - data.progress_percent) : "100%"} remaining`}
        icon={Target}
        trend={data && data.progress_percent > 0 ? "up" : "neutral"}
      />
      <SummaryCard
        title="Projected Payoff"
        value={data?.projected_payoff_date ? formatDate(data.projected_payoff_date) : "—"}
        subtext={`On-track score: ${data?.on_track_score ?? 0}/100`}
        icon={Calendar}
        trend="neutral"
      />
    </div>
  );
}
