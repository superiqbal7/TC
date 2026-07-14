"use client";

import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import { useSyncExternalStore } from "react";

import { ThemeToggle } from "@/components/navigation/theme-toggle";
import { Button } from "@/components/ui/button";
import { useAuth } from "@/hooks/use-auth";
import { useFeatureFlag } from "@/lib/feature-flags";
import { cn } from "@/lib/utils";

export function PremiumNavbar() {
  const pathname = usePathname();
  const router = useRouter();
  const { isAuthenticated, role, logout } = useAuth();
  const guestJobPostingEnabled = useFeatureFlag("guest_job_posting", true);
  const guestTradieOnboardingEnabled = useFeatureFlag("guest_tradie_onboarding", true);
  const demoDashboardsEnabled = useFeatureFlag("demo_dashboards", true);
  const themeSwitcherEnabled = useFeatureFlag("theme_switcher", true);
  const isMounted = useSyncExternalStore(
    () => () => {},
    () => true,
    () => false
  );

  const dashboardPath =
    role === "admin"
      ? "/admin/dashboard"
      : role === "tradie"
      ? "/tradie/dashboard"
      : "/customer/dashboard";
  const startJobPath = guestJobPostingEnabled
    ? "/start-job"
    : isAuthenticated
    ? "/customer/jobs/new"
    : "/auth/login?next=/customer/jobs/new";
  const listBusinessPath = guestTradieOnboardingEnabled
    ? "/join-tradie"
    : isAuthenticated && role === "tradie"
    ? "/tradie/profile"
    : "/auth/register";

  const navLinks = [
    { label: "Home", href: "/" },
    { label: "Find Tradies", href: "/tradies" },
    { label: "Categories", href: "/categories" },
    { label: "For Tradies", href: "/for-tradies" },
    ...(demoDashboardsEnabled
      ? [{ label: "Demo", href: "/preview/customer-dashboard" }]
      : []),
  ];

  const handleLogout = () => {
    logout();
    router.push("/");
  };

  const isLinkActive = (href: string) => {
    if (href === "/preview/customer-dashboard") {
      return pathname.startsWith("/preview");
    }
    if (href === "/") {
      return pathname === "/";
    }
    return pathname === href || pathname.startsWith(`${href}/`);
  };

  return (
    <header className="sticky top-0 z-40 border-b border-border bg-card/95 shadow-[0_8px_30px_rgba(24,54,108,0.08)] backdrop-blur">
      <div className="mx-auto flex w-full max-w-[var(--page-max-width)] items-center justify-between gap-4 px-4 py-3.5 sm:px-6 lg:px-8">
        <Link href="/" className="inline-flex items-center gap-2">
          <span className="inline-flex size-8 items-center justify-center rounded-lg bg-primary text-sm font-bold text-primary-foreground shadow-[var(--soft-shadow)]">
            TC
          </span>
          <span className="text-base font-bold tracking-tight text-foreground sm:text-lg">
            TradieConnect
          </span>
        </Link>

        <nav className="hidden items-center gap-1 md:flex">
          {navLinks.map((link) => {
            const isActive = isLinkActive(link.href);
            return (
              <Link
                key={link.href}
                href={link.href}
                className={cn(
                  "rounded-lg px-3 py-2 text-sm font-semibold text-foreground/80 transition-colors hover:bg-muted hover:text-foreground",
                  isActive ? "bg-secondary text-foreground shadow-[0_2px_10px_rgba(38,74,150,0.14)]" : undefined
                )}
              >
                {link.label}
              </Link>
            );
          })}
        </nav>

        <div className="flex items-center gap-2">
          {themeSwitcherEnabled ? <ThemeToggle /> : null}
          <Link href={startJobPath}>
            <Button variant="cta" size="sm">
              Get quotes
            </Button>
          </Link>

          {isMounted && isAuthenticated ? (
            <>
              <Link href={dashboardPath}>
                <Button variant="outline" size="sm">
                  Dashboard
                </Button>
              </Link>
              <Button variant="ghost" size="sm" onClick={handleLogout}>
                Logout
              </Button>
            </>
          ) : (
            <>
              <Link href="/auth/login">
                <Button variant="outline" size="sm">
                  Login
                </Button>
              </Link>
              <Link href={listBusinessPath}>
                <Button size="sm">List your business</Button>
              </Link>
            </>
          )}
        </div>
      </div>

      <div className="border-t border-border/60 px-4 py-2 md:hidden">
        <div className="mx-auto flex w-full max-w-[var(--page-max-width)] items-center gap-1 overflow-x-auto">
          {navLinks.map((link) => {
            const isActive = isLinkActive(link.href);
            return (
              <Link
                key={`mobile-${link.href}`}
                href={link.href}
                className={cn(
                  "shrink-0 rounded-lg px-3 py-1.5 text-xs font-semibold text-foreground/80 transition-colors hover:bg-muted hover:text-foreground",
                  isActive ? "bg-secondary text-foreground" : undefined
                )}
              >
                {link.label}
              </Link>
            );
          })}
        </div>
      </div>
    </header>
  );
}
