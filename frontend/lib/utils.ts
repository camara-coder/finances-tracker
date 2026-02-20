import { clsx, type ClassValue } from "clsx";
import { twMerge } from "tailwind-merge";

export function cn(...inputs: ClassValue[]) {
  return twMerge(clsx(inputs));
}

export function formatCurrency(amount: number): string {
  return new Intl.NumberFormat("en-US", {
    style: "currency",
    currency: "USD",
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  }).format(amount);
}

export function formatPercent(value: number, decimals = 1): string {
  return `${value.toFixed(decimals)}%`;
}

export function formatDate(dateStr: string): string {
  return new Date(dateStr).toLocaleDateString("en-US", {
    year: "numeric",
    month: "short",
    day: "numeric",
  });
}

export function formatDateShort(dateStr: string): string {
  return new Date(dateStr).toLocaleDateString("en-US", {
    month: "short",
    day: "numeric",
  });
}

export function formatAPR(apr: number): string {
  return `${(apr * 100).toFixed(2)}%`;
}

export function accountTypeLabel(type: string): string {
  const labels: Record<string, string> = {
    credit_card: "Credit Card",
    personal_loan: "Personal Loan",
    auto_loan: "Auto Loan",
    student_loan: "Student Loan",
    mortgage: "Mortgage",
    dmp: "Debt Management Plan",
    other: "Other",
  };
  return labels[type] ?? type;
}

export function transactionTypeColor(type: string): string {
  const colors: Record<string, string> = {
    payment: "text-green-600",
    purchase: "text-red-600",
    fee: "text-orange-600",
    interest: "text-yellow-600",
    adjustment: "text-blue-600",
  };
  return colors[type] ?? "text-gray-600";
}
