import Link from "next/link";

import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";

interface SuccessAction {
  label: string;
  href: string;
  variant?: "default" | "outline" | "cta";
}

interface SuccessStateCardProps {
  title: string;
  message: string;
  points: string[];
  actions: SuccessAction[];
}

export function SuccessStateCard({
  title,
  message,
  points,
  actions,
}: SuccessStateCardProps) {
  return (
    <Card className="border-primary/20 bg-card/95">
      <CardHeader>
        <p className="text-xs font-semibold uppercase tracking-[0.14em] text-primary">
          Success
        </p>
        <CardTitle className="text-2xl">{title}</CardTitle>
      </CardHeader>
      <CardContent className="space-y-4">
        <p className="text-sm text-muted-foreground">{message}</p>
        <ul className="space-y-2">
          {points.map((point) => (
            <li key={point} className="flex items-start gap-2 text-sm text-foreground">
              <span className="mt-0.5 inline-flex size-5 items-center justify-center rounded-full bg-secondary text-xs font-semibold text-secondary-foreground">
                ✓
              </span>
              {point}
            </li>
          ))}
        </ul>
        <div className="flex flex-wrap gap-3 pt-1">
          {actions.map((action) => (
            <Link key={action.href + action.label} href={action.href}>
              <Button variant={action.variant ?? "default"}>{action.label}</Button>
            </Link>
          ))}
        </div>
      </CardContent>
    </Card>
  );
}
