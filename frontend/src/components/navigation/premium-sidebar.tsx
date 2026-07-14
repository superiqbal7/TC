"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";

import { cn } from "@/lib/utils";

export interface PremiumSidebarItem {
  label: string;
  href: string;
}

interface PremiumSidebarProps {
  title: string;
  subtitle?: string;
  items: PremiumSidebarItem[];
}

export function PremiumSidebar({ title, subtitle, items }: PremiumSidebarProps) {
  const pathname = usePathname();

  return (
    <aside className="border-b border-sidebar-border bg-sidebar text-sidebar-foreground md:min-h-screen md:border-b-0 md:border-r">
      <div className="space-y-6 p-4 md:p-5">
        <div className="space-y-1">
          <p className="text-[0.65rem] font-semibold uppercase tracking-[0.18em] text-sidebar-foreground/70">
            Workspace
          </p>
          <h2 className="text-lg font-semibold text-sidebar-foreground">{title}</h2>
          {subtitle ? (
            <p className="text-xs leading-relaxed text-sidebar-foreground/80">{subtitle}</p>
          ) : null}
        </div>

        <nav className="flex flex-wrap gap-2 md:flex-col md:gap-1.5">
          {items.map((item) => {
            const isActive = pathname === item.href || pathname.startsWith(`${item.href}/`);
            return (
              <Link
                key={item.href}
                href={item.href}
                aria-current={isActive ? "page" : undefined}
                className={cn(
                  "rounded-xl px-3 py-2.5 text-sm font-medium transition-colors",
                  isActive
                    ? "bg-sidebar-primary text-sidebar-primary-foreground"
                    : "text-sidebar-foreground/85 hover:bg-sidebar-accent hover:text-sidebar-accent-foreground"
                )}
              >
                {item.label}
              </Link>
            );
          })}
        </nav>
      </div>
    </aside>
  );
}
