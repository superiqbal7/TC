"use client";

import { useEffect, useSyncExternalStore } from "react";
import { usePathname, useRouter } from "next/navigation";

import { useAuth } from "@/hooks/use-auth";
import type { UserRole } from "@/lib/auth/types";

interface RequireAuthProps {
  children: React.ReactNode;
  allowedRoles?: UserRole[];
}

let didHydrateClient = false;

function subscribeHydration(onStoreChange: () => void) {
  if (!didHydrateClient) {
    didHydrateClient = true;
    onStoreChange();
  }

  return () => {};
}

function hydrationSnapshot() {
  return didHydrateClient;
}

function serverHydrationSnapshot() {
  return false;
}

export function RequireAuth({ children, allowedRoles }: RequireAuthProps) {
  const { isAuthenticated, isLoading, role } = useAuth();
  const router = useRouter();
  const pathname = usePathname();
  const isHydrated = useSyncExternalStore(
    subscribeHydration,
    hydrationSnapshot,
    serverHydrationSnapshot
  );

  const roleAllowed =
    !allowedRoles || allowedRoles.length === 0 || allowedRoles.includes(role);

  useEffect(() => {
    if (!isHydrated || isLoading) {
      return;
    }

    if (!isAuthenticated) {
      router.replace(`/auth/login?next=${encodeURIComponent(pathname)}`);
      return;
    }

    if (!roleAllowed) {
      router.replace(defaultDashboardPath(role));
    }
  }, [isAuthenticated, isHydrated, isLoading, pathname, role, roleAllowed, router]);

  if (!isHydrated || isLoading || !isAuthenticated || !roleAllowed) {
    return (
      <div className="flex min-h-[200px] items-center justify-center text-sm text-muted-foreground">
        Checking authentication...
      </div>
    );
  }

  return <>{children}</>;
}

function defaultDashboardPath(role: UserRole) {
  switch (role) {
    case "customer":
      return "/customer/dashboard";
    case "tradie":
      return "/tradie/dashboard";
    case "admin":
      return "/admin/dashboard";
    default:
      return "/";
  }
}
