import { cn } from "@/lib/utils";

export type QuoteInsightLabel =
  | "Best Value"
  | "Fastest Response"
  | "Top Rated"
  | "Closest Tradie"
  | "Recommended";

interface QuoteBadgeProps {
  label: QuoteInsightLabel | string;
}

const badgeStyles: Record<string, string> = {
  "Best Value": "border-emerald-300 bg-emerald-50 text-emerald-700",
  Recommended: "border-blue-300 bg-blue-50 text-blue-700",
  "Top Rated": "border-amber-300 bg-amber-50 text-amber-800",
  "Fastest Response": "border-violet-300 bg-violet-50 text-violet-700",
  "Closest Tradie": "border-cyan-300 bg-cyan-50 text-cyan-700",
};

export function QuoteBadge({ label }: QuoteBadgeProps) {
  return (
    <span
      className={cn(
        "inline-flex rounded-full border px-2.5 py-1 text-xs font-semibold",
        badgeStyles[label] ?? "border-zinc-300 bg-zinc-100 text-zinc-700"
      )}
    >
      {label}
    </span>
  );
}
