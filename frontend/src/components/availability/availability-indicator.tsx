import { Clock3, MapPin, UsersRound } from "lucide-react";

import { AvailabilityBadge } from "@/components/availability/availability-badge";
import { Card, CardContent } from "@/components/ui/card";
import type {
  AvailabilityLevel,
  CategoryAvailabilityItem,
  SuburbAvailabilityItem,
} from "@/lib/api/availability";

interface AvailabilityIndicatorProps {
  title: string;
  subtitle?: string;
  level: AvailabilityLevel;
  score: number;
  activeTradies: number;
  recentJobs: number;
  recentQuotes: number;
  avgResponseMinutes?: number;
  compact?: boolean;
}

export function AvailabilityIndicator({
  title,
  subtitle,
  level,
  score,
  activeTradies,
  recentJobs,
  recentQuotes,
  avgResponseMinutes,
  compact = false,
}: AvailabilityIndicatorProps) {
  return (
    <Card className="border-border/80 bg-card/95">
      <CardContent className={compact ? "space-y-2 p-4" : "space-y-3 p-5"}>
        <div className="flex items-start justify-between gap-3">
          <div>
            <p className="text-sm font-semibold text-foreground">{title}</p>
            {subtitle ? <p className="text-xs text-muted-foreground">{subtitle}</p> : null}
          </div>
          <AvailabilityBadge level={level} score={score} />
        </div>

        <div className="grid gap-2 text-xs text-muted-foreground sm:grid-cols-2">
          <p className="inline-flex items-center gap-1.5">
            <UsersRound className="size-3.5 text-primary" />
            {activeTradies} active tradies
          </p>
          <p className="inline-flex items-center gap-1.5">
            <MapPin className="size-3.5 text-primary" />
            {recentJobs} recent jobs
          </p>
          <p>{recentQuotes} recent quotes</p>
          <p className="inline-flex items-center gap-1.5">
            <Clock3 className="size-3.5 text-primary" />
            {typeof avgResponseMinutes === "number"
              ? `~${Math.round(avgResponseMinutes)} min avg response`
              : "response timing not enough data"}
          </p>
        </div>
      </CardContent>
    </Card>
  );
}

export function categoryIndicatorProps(item: CategoryAvailabilityItem): AvailabilityIndicatorProps {
  return {
    title: item.category_name,
    level: item.availability_level,
    score: item.availability_score,
    activeTradies: item.active_tradies,
    recentJobs: item.recent_jobs,
    recentQuotes: item.recent_quotes,
    avgResponseMinutes: item.avg_response_minutes,
  };
}

export function suburbIndicatorProps(item: SuburbAvailabilityItem): AvailabilityIndicatorProps {
  return {
    title: `${item.suburb} ${item.postcode}`,
    level: item.availability_level,
    score: item.availability_score,
    activeTradies: item.active_tradies,
    recentJobs: item.recent_jobs,
    recentQuotes: item.recent_quotes,
    avgResponseMinutes: item.avg_response_minutes,
  };
}
