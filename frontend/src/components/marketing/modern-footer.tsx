"use client";

import Link from "next/link";
import { useMemo } from "react";

import { useFeatureFlag } from "@/lib/feature-flags";

const footerColumns = [
  {
    title: "Homeowners",
    links: [
      { label: "Post a job", href: "/start-job" },
      { label: "Browse tradies", href: "/tradies" },
      { label: "Categories", href: "/categories" },
      { label: "Cost guides", href: "/" },
    ],
  },
  {
    title: "Tradies & Business",
    links: [
      { label: "For tradies", href: "/for-tradies" },
      { label: "Join as tradie", href: "/join-tradie" },
      { label: "Preview tradie dashboard", href: "/preview/tradie-dashboard" },
    ],
  },
  {
    title: "About",
    links: [
      { label: "About (placeholder)", href: "#" },
      { label: "Our story (placeholder)", href: "#" },
      { label: "Careers (placeholder)", href: "#" },
    ],
  },
  {
    title: "Trust & Support",
    links: [
      { label: "Trust & safety (placeholder)", href: "#" },
      { label: "Contact support (placeholder)", href: "#" },
      { label: "Privacy policy (placeholder)", href: "#" },
      { label: "Terms (placeholder)", href: "#" },
    ],
  },
];

export function ModernFooter() {
  const guestJobPostingEnabled = useFeatureFlag("guest_job_posting", true);
  const guestTradieOnboardingEnabled = useFeatureFlag("guest_tradie_onboarding", true);
  const demoDashboardsEnabled = useFeatureFlag("demo_dashboards", true);

  const columns = useMemo(
    () =>
      footerColumns.map((column) => ({
        ...column,
        links: column.links.filter((link) => {
          if (link.href === "/start-job") {
            return guestJobPostingEnabled;
          }
          if (link.href === "/join-tradie") {
            return guestTradieOnboardingEnabled;
          }
          if (link.href === "/preview/tradie-dashboard") {
            return demoDashboardsEnabled;
          }
          return true;
        }),
      })),
    [demoDashboardsEnabled, guestJobPostingEnabled, guestTradieOnboardingEnabled]
  );

  return (
    <footer className="mt-16 border-t border-border/80 bg-card/80">
      <div className="mx-auto grid w-full max-w-[var(--page-max-width)] gap-8 px-4 py-10 sm:grid-cols-2 sm:px-6 lg:grid-cols-5 lg:px-8">
        <div className="space-y-3">
          <p className="inline-flex size-9 items-center justify-center rounded-lg bg-primary text-sm font-bold text-primary-foreground">
            TC
          </p>
          <div>
            <p className="text-lg font-semibold tracking-tight text-foreground">TradieConnect</p>
            <p className="text-sm text-muted-foreground">
              Guided marketplace for customers, tradies, and service businesses.
            </p>
          </div>
        </div>

        {columns.map((column) => (
          <div key={column.title} className="space-y-2">
            <p className="text-sm font-semibold text-foreground">{column.title}</p>
            <ul className="space-y-1.5">
              {column.links.map((link) => (
                <li key={link.label}>
                  <Link href={link.href} className="text-sm text-muted-foreground hover:text-foreground">
                    {link.label}
                  </Link>
                </li>
              ))}
            </ul>
          </div>
        ))}
      </div>
    </footer>
  );
}
