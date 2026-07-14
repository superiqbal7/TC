import Link from "next/link";

import { buttonVariants } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";

interface EmptyStateCardProps {
  title: string;
  description: string;
  ctaLabel?: string;
  ctaHref?: string;
}

export function EmptyStateCard({
  title,
  description,
  ctaLabel,
  ctaHref,
}: EmptyStateCardProps) {
  return (
    <Card>
      <CardHeader>
        <CardTitle className="text-base">{title}</CardTitle>
      </CardHeader>
      <CardContent className="space-y-3">
        <p className="text-sm text-muted-foreground">{description}</p>
        {ctaLabel && ctaHref ? (
          <Link href={ctaHref} className={buttonVariants({ size: "sm" })}>
            {ctaLabel}
          </Link>
        ) : null}
      </CardContent>
    </Card>
  );
}
