"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";

import { cn } from "@/lib/utils";

export interface SidebarItem {
  label: string;
  href: string;
}

interface SidebarProps {
  title: string;
  items: SidebarItem[];
}

export function Sidebar({ title, items }: SidebarProps) {
  const pathname = usePathname();

  return (
    <aside className="border-b bg-muted/20 md:min-h-screen md:border-b-0 md:border-r">
      <div className="space-y-6 p-4">
        <div>
          <p className="text-xs uppercase tracking-[0.2em] text-muted-foreground">Portal</p>
          <h2 className="text-lg font-semibold">{title}</h2>
        </div>

        <nav className="flex flex-wrap gap-2 md:flex-col md:gap-1">
          {items.map((item) => {
            const isActive =
              pathname === item.href || pathname.startsWith(`${item.href}/`);

            return (
              <Link
                key={item.href}
                href={item.href}
                aria-current={isActive ? "page" : undefined}
                className={cn(
                  "rounded-md px-3 py-2 text-sm transition-colors hover:bg-accent hover:text-accent-foreground",
                  isActive
                    ? "bg-accent font-medium text-accent-foreground shadow-xs"
                    : "text-muted-foreground"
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
