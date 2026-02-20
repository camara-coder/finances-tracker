"use client";

import Link from "next/link";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import { DebtProgressBar } from "./debt-progress-bar";
import { formatCurrency, formatAPR, accountTypeLabel } from "@/lib/utils";
import type { DebtAccount } from "@/lib/types";

interface DebtCardProps {
  account: DebtAccount;
}

export function DebtCard({ account }: DebtCardProps) {
  const progressPercent = account.original_balance > 0
    ? Math.max(0, (1 - account.current_balance / account.original_balance) * 100)
    : 0;

  return (
    <Link href={`/accounts/${account.id}`}>
      <Card className="hover:border-primary/50 transition-colors cursor-pointer h-full">
        <CardHeader className="pb-2">
          <div className="flex items-start justify-between gap-2">
            <CardTitle className="text-base leading-tight">{account.name}</CardTitle>
            <Badge variant="secondary" className="shrink-0 text-xs">
              {accountTypeLabel(account.account_type)}
            </Badge>
          </div>
          <p className="text-sm text-muted-foreground">{account.institution}</p>
        </CardHeader>
        <CardContent className="space-y-3">
          <div className="flex justify-between items-baseline">
            <div>
              <p className="text-2xl font-bold">{formatCurrency(account.current_balance)}</p>
              <p className="text-xs text-muted-foreground">
                of {formatCurrency(account.original_balance)} original
              </p>
            </div>
            <div className="text-right">
              <p className="text-sm font-medium text-muted-foreground">APR</p>
              <p className="text-lg font-semibold">{formatAPR(account.apr)}</p>
            </div>
          </div>

          <DebtProgressBar progressPercent={progressPercent} />

          <div className="flex justify-between text-xs text-muted-foreground pt-1">
            <span>Min payment: {formatCurrency(account.minimum_payment)}/mo</span>
            {account.due_date_day && <span>Due: day {account.due_date_day}</span>}
          </div>
        </CardContent>
      </Card>
    </Link>
  );
}
