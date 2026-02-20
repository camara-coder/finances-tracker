"use client";

import { DebtCard } from "./debt-card";
import { Skeleton } from "@/components/ui/skeleton";
import { Card } from "@/components/ui/card";
import type { DebtAccount } from "@/lib/types";

interface DebtListProps {
  accounts?: DebtAccount[];
  isLoading: boolean;
}

export function DebtList({ accounts, isLoading }: DebtListProps) {
  if (isLoading) {
    return (
      <div className="grid gap-4 grid-cols-1 md:grid-cols-2 xl:grid-cols-3">
        {Array.from({ length: 5 }).map((_, i) => (
          <Card key={i} className="p-6 space-y-3">
            <Skeleton className="h-5 w-3/4" />
            <Skeleton className="h-4 w-1/2" />
            <Skeleton className="h-8 w-full mt-2" />
            <Skeleton className="h-2 w-full" />
            <Skeleton className="h-4 w-2/3" />
          </Card>
        ))}
      </div>
    );
  }

  if (!accounts?.length) {
    return (
      <div className="text-center py-12 text-muted-foreground">
        <p className="text-lg">No debt accounts yet.</p>
        <p className="text-sm mt-1">Add your first account to get started.</p>
      </div>
    );
  }

  return (
    <div className="grid gap-4 grid-cols-1 md:grid-cols-2 xl:grid-cols-3">
      {accounts.map((account) => (
        <DebtCard key={account.id} account={account} />
      ))}
    </div>
  );
}
