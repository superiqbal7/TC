import Link from "next/link";

import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";

interface DemoDashboardCardProps {
  title: string;
  description: string;
  href: string;
  stats: Array<{ label: string; value: string }>;
}

export function DemoDashboardCard({
  title,
  description,
  href,
  stats,
}: DemoDashboardCardProps) {
  return (
    <Card className="border-primary/20 bg-card">
      <CardHeader>
        <CardTitle className="text-[1.1rem]">{title}</CardTitle>
        <p className="text-[0.98rem] text-muted-foreground">{description}</p>
      </CardHeader>
      <CardContent className="space-y-4">
        <div className="grid grid-cols-2 gap-3">
          {stats.map((stat) => (
            <div key={stat.label} className="rounded-xl border border-border bg-background p-3">
              <p className="text-xs font-medium text-muted-foreground">{stat.label}</p>
              <p className="mt-1 text-xl font-semibold text-foreground">{stat.value}</p>
            </div>
          ))}
        </div>

        <Link href={href}>
          <Button className="w-full" variant="outline">
            Open preview
          </Button>
        </Link>
      </CardContent>
    </Card>
  );
}
