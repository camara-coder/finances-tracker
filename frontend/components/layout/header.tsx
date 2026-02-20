"use client";

import { useAuth } from "@/hooks/use-auth";
import { Button } from "@/components/ui/button";
import { useNotifications } from "@/hooks/use-notifications";
import { Bell, LogOut } from "lucide-react";
import Link from "next/link";

export function Header() {
  const { user, logout } = useAuth();
  const { data } = useNotifications();
  const unreadCount = data?.unread_count ?? 0;

  return (
    <header className="h-16 border-b bg-background/95 backdrop-blur supports-[backdrop-filter]:bg-background/60 flex items-center px-6 gap-4">
      <div className="flex-1">
        <h1 className="text-lg font-semibold text-primary">Debt Freedom Tracker</h1>
      </div>

      <Link href="/notifications" className="relative">
        <Button variant="ghost" size="icon">
          <Bell className="h-5 w-5" />
          {unreadCount > 0 && (
            <span className="absolute -top-1 -right-1 h-5 w-5 rounded-full bg-destructive text-destructive-foreground text-xs flex items-center justify-center">
              {unreadCount > 9 ? "9+" : unreadCount}
            </span>
          )}
        </Button>
      </Link>

      <div className="flex items-center gap-3">
        <div className="text-sm text-right hidden sm:block">
          <p className="font-medium">{user?.first_name} {user?.last_name}</p>
          <p className="text-muted-foreground text-xs">{user?.email}</p>
        </div>
        <Button variant="ghost" size="icon" onClick={logout} title="Sign out">
          <LogOut className="h-5 w-5" />
        </Button>
      </div>
    </header>
  );
}
