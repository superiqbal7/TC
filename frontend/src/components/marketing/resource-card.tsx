import Link from "next/link";

import { Card, CardContent } from "@/components/ui/card";

interface ResourceCardProps {
  title: string;
  description: string;
  href?: string;
}

export function ResourceCard({ title, description, href = "#" }: ResourceCardProps) {
  return (
    <Link href={href} className="block">
      <Card className="h-full border-border bg-card shadow-[var(--soft-shadow)] transition-all hover:-translate-y-0.5 hover:border-primary/45 hover:shadow-[var(--hard-shadow)]">
        <CardContent className="space-y-2 p-4">
          <p className="text-[1.04rem] font-semibold text-foreground">{title}</p>
          <p className="text-[0.98rem] text-muted-foreground">{description}</p>
          <p className="text-xs font-semibold uppercase tracking-[0.12em] text-primary">
            Read more
          </p>
        </CardContent>
      </Card>
    </Link>
  );
}
