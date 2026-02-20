"use client";

import { useQuery } from "@tanstack/react-query";
import { debtsApi } from "@/lib/api";

export function useDebts() {
  return useQuery({
    queryKey: ["debts"],
    queryFn: () => debtsApi.list(),
    staleTime: 5 * 60 * 1000,
  });
}

export function useDebt(id: string) {
  return useQuery({
    queryKey: ["debts", id],
    queryFn: () => debtsApi.get(id),
    enabled: !!id,
    staleTime: 5 * 60 * 1000,
  });
}

export function useDebtTransactions(id: string) {
  return useQuery({
    queryKey: ["debts", id, "transactions"],
    queryFn: () => debtsApi.getTransactions(id),
    enabled: !!id,
    staleTime: 5 * 60 * 1000,
  });
}
