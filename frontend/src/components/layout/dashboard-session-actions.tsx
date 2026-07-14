"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";

import { Button } from "@/components/ui/button";
import { useAuth } from "@/hooks/use-auth";

export function DashboardSessionActions() {
  const { session, logout } = useAuth();
  const router = useRouter();

  const handleLogout = () => {
    logout();
    router.replace("/auth/login");
  };

  return (
    <div className="flex items-center gap-2">
      {session?.email ? (
        <p className="hidden max-w-[220px] truncate text-xs text-muted-foreground sm:block">
          {session.email}
        </p>
      ) : null}

      <Link
        href="/"
        className="inline-flex h-7 items-center justify-center rounded-md border border-border bg-background px-3 text-[0.8rem] font-medium transition-colors hover:bg-muted"
      >
        Public site
      </Link>

      <Button type="button" size="sm" onClick={handleLogout}>
        Logout
      </Button>
    </div>
  );
}
