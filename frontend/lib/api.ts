import axios from "axios";
import type {
  ApiResponse,
  AuthResponse,
  DebtAccount,
  Transaction,
  DashboardAnalytics,
  NotificationListResponse,
  Insight,
  User,
} from "./types";

const BASE_URL = process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080";

const apiClient = axios.create({
  baseURL: `${BASE_URL}/api/v1`,
  headers: { "Content-Type": "application/json" },
});

// Request interceptor: attach Bearer token
apiClient.interceptors.request.use((config) => {
  if (typeof window !== "undefined") {
    const stored = localStorage.getItem("auth-storage");
    if (stored) {
      try {
        const parsed = JSON.parse(stored);
        const token = parsed?.state?.accessToken;
        if (token) {
          config.headers.Authorization = `Bearer ${token}`;
        }
      } catch {
        // ignore
      }
    }
  }
  return config;
});

// Response interceptor: on 401 try refresh, else clear auth + redirect
apiClient.interceptors.response.use(
  (response) => response,
  async (error) => {
    const original = error.config;

    if (error.response?.status === 401 && !original._retry) {
      original._retry = true;

      try {
        const stored = localStorage.getItem("auth-storage");
        if (!stored) throw new Error("no stored auth");

        const parsed = JSON.parse(stored);
        const refreshToken = parsed?.state?.refreshToken;
        if (!refreshToken) throw new Error("no refresh token");

        const response = await axios.post(`${BASE_URL}/api/v1/auth/refresh`, {
          refresh_token: refreshToken,
        });

        const { access_token, refresh_token } = response.data.data ?? response.data;

        // Update stored tokens
        parsed.state.accessToken = access_token;
        parsed.state.refreshToken = refresh_token;
        localStorage.setItem("auth-storage", JSON.stringify(parsed));

        original.headers.Authorization = `Bearer ${access_token}`;
        return apiClient(original);
      } catch {
        // Clear auth and redirect
        localStorage.removeItem("auth-storage");
        if (typeof window !== "undefined") {
          window.location.href = "/login";
        }
        return Promise.reject(error);
      }
    }

    return Promise.reject(error);
  }
);

// Auth
export const authApi = {
  signup: (data: { email: string; password: string; first_name: string; last_name: string }) =>
    apiClient.post<ApiResponse<AuthResponse>>("/auth/signup", data).then((r) => r.data),

  login: (data: { email: string; password: string }) =>
    apiClient.post<ApiResponse<AuthResponse>>("/auth/login", data).then((r) => r.data),

  refresh: (refreshToken: string) =>
    apiClient.post<ApiResponse<{ access_token: string; refresh_token: string }>>("/auth/refresh", {
      refresh_token: refreshToken,
    }).then((r) => r.data),
};

// Users
export const usersApi = {
  getMe: () => apiClient.get<ApiResponse<User>>("/users/me").then((r) => r.data.data!),

  updateMe: (data: Partial<Pick<User, "first_name" | "last_name">>) =>
    apiClient.patch<ApiResponse<User>>("/users/me", data).then((r) => r.data.data!),
};

// Debts
export const debtsApi = {
  list: () => apiClient.get<ApiResponse<DebtAccount[]>>("/debts").then((r) => r.data.data ?? []),

  get: (id: string) =>
    apiClient.get<ApiResponse<DebtAccount>>(`/debts/${id}`).then((r) => r.data.data!),

  create: (data: Partial<DebtAccount>) =>
    apiClient.post<ApiResponse<DebtAccount>>("/debts", data).then((r) => r.data.data!),

  update: (id: string, data: Partial<DebtAccount>) =>
    apiClient.patch<ApiResponse<DebtAccount>>(`/debts/${id}`, data).then((r) => r.data.data!),

  delete: (id: string) =>
    apiClient.delete<ApiResponse<{ deleted: boolean }>>(`/debts/${id}`).then((r) => r.data),

  getTransactions: (id: string) =>
    apiClient.get<ApiResponse<Transaction[]>>(`/debts/${id}/transactions`).then((r) => r.data.data ?? []),
};

// Transactions
export const transactionsApi = {
  list: (params?: { limit?: number; offset?: number }) =>
    apiClient.get<ApiResponse<Transaction[]>>("/transactions", { params }).then((r) => r.data.data ?? []),
};

// Analytics
export const analyticsApi = {
  dashboard: () =>
    apiClient.get<ApiResponse<DashboardAnalytics>>("/analytics/dashboard").then((r) => r.data.data!),

  progress: () =>
    apiClient.get<ApiResponse<unknown>>("/analytics/progress").then((r) => r.data.data),

  projections: () =>
    apiClient.get<ApiResponse<unknown>>("/analytics/projections").then((r) => r.data.data),
};

// Notifications
export const notificationsApi = {
  list: () =>
    apiClient.get<ApiResponse<NotificationListResponse>>("/notifications").then((r) => r.data.data!),

  markRead: (id: string) =>
    apiClient.patch<ApiResponse<unknown>>(`/notifications/${id}/read`).then((r) => r.data),

  markAllRead: () =>
    apiClient.patch<ApiResponse<unknown>>("/notifications/read-all").then((r) => r.data),
};

// Insights
export const insightsApi = {
  list: () =>
    apiClient.get<ApiResponse<Insight[]>>("/insights").then((r) => r.data.data ?? []),

  addFeedback: (id: string, feedback: "helpful" | "not_helpful") =>
    apiClient.post<ApiResponse<unknown>>(`/insights/${id}/feedback`, { feedback }).then((r) => r.data),
};

export default apiClient;
