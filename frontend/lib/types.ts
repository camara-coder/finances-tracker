// API Response wrapper
export interface ApiResponse<T> {
  success: boolean;
  data?: T;
  error?: {
    code: string;
    message: string;
  };
  meta: {
    timestamp: string;
    request_id: string;
  };
}

// User
export interface User {
  id: string;
  email: string;
  first_name: string;
  last_name: string;
  created_at: string;
  updated_at: string;
}

export interface AuthResponse {
  user: User;
  access_token: string;
  refresh_token: string;
}

// Debt Accounts
export type AccountType =
  | "credit_card"
  | "personal_loan"
  | "auto_loan"
  | "student_loan"
  | "mortgage"
  | "dmp"
  | "other";

export interface DebtAccount {
  id: string;
  user_id: string;
  name: string;
  account_type: AccountType;
  institution: string;
  current_balance: number;
  original_balance: number;
  credit_limit?: number;
  apr: number;
  minimum_payment: number;
  due_date_day?: number;
  is_active: boolean;
  plaid_account_id?: string;
  created_at: string;
  updated_at: string;
}

// Transactions
export type TransactionType =
  | "payment"
  | "purchase"
  | "fee"
  | "interest"
  | "adjustment";

export interface Transaction {
  id: string;
  account_id: string;
  user_id: string;
  plaid_transaction_id?: string;
  type: TransactionType;
  amount: number;
  description: string;
  merchant_name?: string;
  date: string;
  pending: boolean;
  balance_after?: number;
  created_at: string;
}

// Analytics
export interface AccountSummary {
  id: string;
  name: string;
  account_type: string;
  current_balance: number;
  original_balance: number;
  apr: number;
  minimum_payment: number;
  progress_percent: number;
}

export interface MonthlyDataPoint {
  month: string;
  actual?: number;
  projected?: number;
}

export interface DashboardAnalytics {
  total_debt_remaining: number;
  total_original_debt: number;
  total_paid: number;
  progress_percent: number;
  projected_payoff_date?: string;
  monthly_reduction: number;
  on_track_score: number;
  account_summaries: AccountSummary[];
  chart_data: MonthlyDataPoint[];
}

// Notifications
export type NotificationType =
  | "payment_due"
  | "payment_made"
  | "milestone"
  | "anomaly"
  | "insight"
  | "system";

export interface Notification {
  id: string;
  user_id: string;
  account_id?: string;
  type: NotificationType;
  title: string;
  message: string;
  is_read: boolean;
  metadata?: Record<string, unknown>;
  created_at: string;
}

export interface NotificationListResponse {
  notifications: Notification[];
  unread_count: number;
}

// Insights
export type InsightType =
  | "progress_summary"
  | "payment_optimization"
  | "spending_pattern"
  | "anomaly_explanation"
  | "celebration";

export interface Insight {
  id: string;
  user_id: string;
  insight_type: InsightType;
  content: string;
  metadata?: Record<string, unknown>;
  helpful_votes: number;
  not_helpful_votes: number;
  expires_at?: string;
  created_at: string;
}

// Payment Plan
export interface PaymentPlan {
  account_id: string;
  projected_payoff_date?: string;
  monthly_payment: number;
  apr: number;
}
