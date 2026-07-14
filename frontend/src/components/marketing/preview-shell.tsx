import Link from "next/link";
import { type ReactNode } from "react";

import { Button } from "@/components/ui/button";

interface PreviewShellProps {
  title: string;
  description: string;
  badge: string;
  children: ReactNode;
}

export function PreviewShell({ title, description, badge, children }: PreviewShellProps) {
  return (
    <section className="mx-auto w-full max-w-[var(--page-max-width)] space-y-6 px-4 py-10 sm:px-6 lg:px-8">
      <header className="space-y-3">
        <p className="inline-flex rounded-full border border-primary/25 bg-primary/10 px-3 py-1 text-xs font-semibold uppercase tracking-[0.12em] text-primary">
          {badge}
        </p>
        <h1 className="text-3xl font-semibold tracking-tight text-foreground sm:text-4xl">
          {title}
        </h1>
        <p className="max-w-2xl text-sm text-muted-foreground sm:text-base">{description}</p>
        <div className="flex flex-wrap gap-3">
          <Link href="/auth/register">
            <Button variant="cta">Create account</Button>
          </Link>
          <Link href="/start-job">
            <Button variant="outline">Post a job now</Button>
          </Link>
        </div>
      </header>
      {children}
    </section>
  );
}
