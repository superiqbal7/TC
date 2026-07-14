"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";

import { cn } from "@/lib/utils";
import { useAuth } from "@/hooks/use-auth";

const publicLinks = [
  { label: "Home", href: "/" },
  { label: "Categories", href: "/categories" },
  { label: "Tradies", href: "/tradies" },
];

export function Navbar() {
  const { isAuthenticated, role, logout } = useAuth();
  const pathname = usePathname();
  const dashboardPath =
    role === "admin"
      ? "/admin/dashboard"
      : role === "tradie"
        ? "/tradie/dashboard"
        : "/customer/dashboard";

  return (
    <header className="border-b bg-background/90 backdrop-blur">
      <div className="mx-auto w-full max-w-[var(--page-max-width)] px-4 py-4 sm:px-6 lg:px-8">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <Link href="/" className="text-lg font-semibold tracking-tight">
            TradieConnect
          </Link>

          {isAuthenticated ? (
            <div className="flex items-center gap-2">
              <Link
                href={dashboardPath}
                className="inline-flex h-7 items-center justify-center rounded-md border border-border bg-background px-3 text-[0.8rem] font-medium transition-colors hover:bg-muted"
              >
                Dashboard
              </Link>
              <button
                type="button"
                onClick={logout}
                className="inline-flex h-7 items-center justify-center rounded-md bg-primary px-3 text-[0.8rem] font-medium text-primary-foreground transition-colors hover:bg-primary/90"
              >
                Logout
              </button>
            </div>
          ) : (
            <div className="flex items-center gap-2">
              <Link
                href="/auth/login"
                className="inline-flex h-7 items-center justify-center rounded-md border border-border bg-background px-3 text-[0.8rem] font-medium transition-colors hover:bg-muted"
              >
                Login
              </Link>
              <Link
                href="/auth/register"
                className="inline-flex h-7 items-center justify-center rounded-md bg-primary px-3 text-[0.8rem] font-medium text-primary-foreground transition-colors hover:bg-primary/90"
              >
                Register
              </Link>
            </div>
          )}
        </div>

        <nav className="mt-3 flex flex-wrap items-center gap-2">
          {publicLinks.map((link) => {
            const isActive =
              pathname === link.href || (link.href !== "/" && pathname.startsWith(`${link.href}/`));

            return (
              <Link
                key={link.href}
                href={link.href}
                aria-current={isActive ? "page" : undefined}
                className={cn(
                  "rounded-md px-2 py-1 text-sm text-muted-foreground transition-colors hover:bg-accent hover:text-foreground",
                  isActive ? "bg-accent font-medium text-foreground" : undefined
                )}
              >
                {link.label}
              </Link>
            );
          })}
        </nav>
      </div>
    </header>
  );
}
