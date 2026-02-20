"use client";

import { useQuery } from "@tanstack/react-query";
import { transactionsApi } from "@/lib/api";

export function useTransactions(limit = 20) {
  return useQuery({
    queryKey: ["transactions", { limit }],
    queryFn: () => transactionsApi.list({ limit }),
    staleTime: 5 * 60 * 1000,
  });
}
