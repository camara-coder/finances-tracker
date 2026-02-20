"use client";

import { useParams } from "next/navigation";
import Link from "next/link";
import { DashboardShell } from "@/components/layout/dashboard-shell";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import { Skeleton } from "@/components/ui/skeleton";
import { DebtProgressBar } from "@/components/debt/debt-progress-bar";
import { RecentTransactions } from "@/components/dashboard/recent-transactions";
import { useDebt, useDebtTransactions } from "@/hooks/use-debts";
import { formatCurrency, formatAPR, accountTypeLabel } from "@/lib/utils";
import { ArrowLeft } from "lucide-react";
import { Button } from "@/components/ui/button";

export default function AccountDetailPage() {
  const params = useParams();
  const id = params.id as string;

  const { data: account, isLoading: accountLoading } = useDebt(id);
  const { data: transactions, isLoading: txLoading } = useDebtTransactions(id);

  const progressPercent = account && account.original_balance > 0
    ? Math.max(0, (1 - account.current_balance / account.original_balance) * 100)
    : 0;

  return (
    <DashboardShell>
      <div className="space-y-6">
        <div className="flex items-center gap-3">
          <Button variant="ghost" size="icon" asChild>
            <Link href="/">
              <ArrowLeft className="h-4 w-4" />
            </Link>
          </Button>
          <div>
            {accountLoading ? (
              <Skeleton className="h-7 w-48" />
            ) : (
              <h2 className="text-2xl font-bold">{account?.name}</h2>
            )}
            <p className="text-muted-foreground text-sm">{account?.institution}</p>
          </div>
        </div>

        {accountLoading ? (
          <Card>
            <CardContent className="p-6 space-y-4">
              {Array.from({ length: 4 }).map((_, i) => <Skeleton key={i} className="h-6 w-full" />)}
            </CardContent>
          </Card>
        ) : account ? (
          <div className="grid gap-4 md:grid-cols-2">
            <Card>
              <CardHeader>
                <CardTitle className="text-base flex items-center justify-between">
                  Account Details
                  <Badge variant="secondary">{accountTypeLabel(account.account_type)}</Badge>
                </CardTitle>
              </CardHeader>
              <CardContent className="space-y-4">
                <div className="grid grid-cols-2 gap-4 text-sm">
                  <div>
                    <p className="text-muted-foreground">Current Balance</p>
                    <p className="text-xl font-bold">{formatCurrency(account.current_balance)}</p>
                  </div>
                  <div>
                    <p className="text-muted-foreground">Original Balance</p>
                    <p className="text-xl font-bold">{formatCurrency(account.original_balance)}</p>
                  </div>
                  <div>
                    <p className="text-muted-foreground">APR</p>
                    <p className="font-semibold">{formatAPR(account.apr)}</p>
                  </div>
                  <div>
                    <p className="text-muted-foreground">Min Payment</p>
                    <p className="font-semibold">{formatCurrency(account.minimum_payment)}/mo</p>
                  </div>
                  {account.credit_limit && (
                    <div>
                      <p className="text-muted-foreground">Credit Limit</p>
                      <p className="font-semibold">{formatCurrency(account.credit_limit)}</p>
                    </div>
                  )}
                  {account.due_date_day && (
                    <div>
                      <p className="text-muted-foreground">Due Date</p>
                      <p className="font-semibold">Day {account.due_date_day}</p>
                    </div>
                  )}
                </div>
                <DebtProgressBar progressPercent={progressPercent} />
              </CardContent>
            </Card>

            <Card>
              <CardHeader>
                <CardTitle className="text-base">Payoff Summary</CardTitle>
              </CardHeader>
              <CardContent className="space-y-3">
                <div className="text-sm space-y-2">
                  <div className="flex justify-between">
                    <span className="text-muted-foreground">Paid off so far</span>
                    <span className="font-medium">
                      {formatCurrency(account.original_balance - account.current_balance)}
                    </span>
                  </div>
                  <div className="flex justify-between">
                    <span className="text-muted-foreground">Remaining</span>
                    <span className="font-medium">{formatCurrency(account.current_balance)}</span>
                  </div>
                  <div className="flex justify-between">
                    <span className="text-muted-foreground">Progress</span>
                    <span className="font-medium text-green-600">{progressPercent.toFixed(1)}%</span>
                  </div>
                </div>
              </CardContent>
            </Card>
          </div>
        ) : null}

        <RecentTransactions transactions={transactions} isLoading={txLoading} />
      </div>
    </DashboardShell>
  );
}
