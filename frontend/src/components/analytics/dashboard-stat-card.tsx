import type { ComponentType } from "react";
import { ArrowDownRight, ArrowRight, ArrowUpRight } from "lucide-react";

import { Sparkline } from "@/components/analytics/sparkline";
import { Card, CardContent, CardHeader } from "@/components/ui/card";
import { cn } from "@/lib/utils";

type TrendTone = "positive" | "negative" | "neutral" | "attention";

interface DashboardStatCardProps {
  title: string;
  value: string | number;
  subtitle?: string;
  icon: ComponentType<{ className?: string }>;
  trendLabel: string;
  trendTone?: TrendTone;
  series?: number[];
}

export function DashboardStatCard({
  title,
  value,
  subtitle,
  icon: Icon,
  trendLabel,
  trendTone = "neutral",
  series = [1, 1, 1, 1, 1, 1, 1],
}: DashboardStatCardProps) {
  const toneClasses = trendToneToClasses(trendTone);
  const trendIcon =
    trendTone === "positive" ? ArrowUpRight : trendTone === "negative" ? ArrowDownRight : ArrowRight;
  const TrendIcon = trendIcon;

  return (
    <Card className="h-full border-border/90 bg-card shadow-[var(--soft-shadow)] transition-all hover:-translate-y-0.5 hover:shadow-[var(--hard-shadow)]">
      <CardHeader className="pb-2">
        <div className="flex items-start justify-between gap-3">
          <div>
            <p className="text-xs font-semibold uppercase tracking-[0.12em] text-muted-foreground">
              {title}
            </p>
            <p className="mt-2 text-3xl font-semibold tracking-tight text-foreground">{value}</p>
          </div>
          <span className="inline-flex size-9 items-center justify-center rounded-xl bg-secondary text-secondary-foreground">
            <Icon className="size-4.5" />
          </span>
        </div>
      </CardHeader>
      <CardContent className="space-y-2">
        {subtitle ? <p className="text-sm text-muted-foreground">{subtitle}</p> : null}
        <Sparkline points={series} tone={trendToneToSparklineTone(trendTone)} />
        <p
          className={cn(
            "inline-flex items-center gap-1 rounded-md px-2 py-1 text-xs font-semibold",
            toneClasses
          )}
        >
          <TrendIcon className="size-3.5" />
          {trendLabel}
        </p>
      </CardContent>
    </Card>
  );
}

function trendToneToClasses(tone: TrendTone) {
  switch (tone) {
    case "positive":
      return "bg-emerald-100 text-emerald-700 dark:bg-emerald-500/20 dark:text-emerald-300";
    case "negative":
      return "bg-rose-100 text-rose-700 dark:bg-rose-500/20 dark:text-rose-300";
    case "attention":
      return "bg-amber-100 text-amber-700 dark:bg-amber-500/20 dark:text-amber-300";
    default:
      return "bg-blue-100 text-blue-700 dark:bg-blue-500/20 dark:text-blue-300";
  }
}

function trendToneToSparklineTone(tone: TrendTone) {
  switch (tone) {
    case "positive":
      return "success" as const;
    case "negative":
      return "danger" as const;
    case "attention":
      return "warning" as const;
    default:
      return "primary" as const;
  }
}
