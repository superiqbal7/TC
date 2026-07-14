import { cn } from "@/lib/utils";
import type { AvailabilityLevel } from "@/lib/api/availability";

interface AvailabilityBadgeProps {
  level: AvailabilityLevel;
  score?: number;
  className?: string;
}

const levelConfig: Record<
  AvailabilityLevel,
  { label: string; className: string }
> = {
  high: {
    label: "High availability",
    className:
      "border-emerald-300 bg-emerald-500/10 text-emerald-700 dark:border-emerald-500/40 dark:text-emerald-300",
  },
  medium: {
    label: "Medium availability",
    className:
      "border-amber-300 bg-amber-500/10 text-amber-700 dark:border-amber-500/40 dark:text-amber-300",
  },
  low: {
    label: "Low availability",
    className:
      "border-rose-300 bg-rose-500/10 text-rose-700 dark:border-rose-500/40 dark:text-rose-300",
  },
};

export function AvailabilityBadge({ level, score, className }: AvailabilityBadgeProps) {
  const config = levelConfig[level] ?? levelConfig.medium;
  return (
    <span
      className={cn(
        "inline-flex items-center gap-1.5 rounded-full border px-2.5 py-1 text-xs font-semibold",
        config.className,
        className
      )}
    >
      <span>{config.label}</span>
      {typeof score === "number" ? <span>({score})</span> : null}
    </span>
  );
}
