"use client";

import { useRouter } from "next/navigation";
import { useAuthStore } from "@/stores/auth-store";
import { authApi } from "@/lib/api";

export function useAuth() {
  const router = useRouter();
  const { user, isAuthenticated, setAuth, clearAuth } = useAuthStore();

  const login = async (email: string, password: string) => {
    const response = await authApi.login({ email, password });
    if (!response.success || !response.data) {
      throw new Error(response.error?.message ?? "Login failed");
    }
    const { user, access_token, refresh_token } = response.data;
    setAuth(user, access_token, refresh_token);
    router.push("/");
  };

  const signup = async (
    email: string,
    password: string,
    firstName: string,
    lastName: string
  ) => {
    const response = await authApi.signup({
      email,
      password,
      first_name: firstName,
      last_name: lastName,
    });
    if (!response.success || !response.data) {
      throw new Error(response.error?.message ?? "Signup failed");
    }
    const { user, access_token, refresh_token } = response.data;
    setAuth(user, access_token, refresh_token);
    router.push("/");
  };

  const logout = () => {
    clearAuth();
    router.push("/login");
  };

  return { user, isAuthenticated, login, signup, logout };
}
