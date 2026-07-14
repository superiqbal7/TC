import { type ReactNode } from "react";

import { DashboardSessionActions } from "@/components/layout/dashboard-session-actions";
import {
  PremiumSidebar,
  type PremiumSidebarItem,
} from "@/components/navigation/premium-sidebar";

interface DashboardLayoutProps {
  roleTitle: string;
  sidebarItems: PremiumSidebarItem[];
  children: ReactNode;
}

export function DashboardLayout({
  roleTitle,
  sidebarItems,
  children,
}: DashboardLayoutProps) {
  return (
    <div className="min-h-screen bg-background md:grid md:grid-cols-[280px_1fr]">
      <PremiumSidebar
        title={`${roleTitle} Portal`}
        subtitle="Use the menu to manage your marketplace workflow."
        items={sidebarItems}
      />

      <div className="flex min-h-screen flex-col">
        <header className="border-b border-border/80 bg-card/85 px-4 py-4 backdrop-blur sm:px-6 lg:px-8">
          <div className="mx-auto flex w-full max-w-[var(--page-max-width)] items-center justify-between gap-3">
            <div>
              <p className="text-xs font-semibold uppercase tracking-[0.14em] text-primary">
                {roleTitle}
              </p>
              <h1 className="text-xl font-semibold tracking-tight text-foreground sm:text-2xl">
                Dashboard
              </h1>
            </div>
            <DashboardSessionActions />
          </div>
        </header>

        <main className="flex-1 px-4 py-6 sm:px-6 lg:px-8">
          <div className="mx-auto w-full max-w-[var(--page-max-width)]">{children}</div>
        </main>
      </div>
    </div>
  );
}
