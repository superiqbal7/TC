import { cn } from "@/lib/utils";

interface MatchScoreBadgeProps {
  score: number;
}

function scoreTone(score: number) {
  if (score >= 85) {
    return "border-emerald-300 bg-emerald-50 text-emerald-700";
  }
  if (score >= 70) {
    return "border-amber-300 bg-amber-50 text-amber-700";
  }
  return "border-slate-300 bg-slate-100 text-slate-700";
}

export function MatchScoreBadge({ score }: MatchScoreBadgeProps) {
  return (
    <span
      className={cn(
        "inline-flex rounded-full border px-2.5 py-1 text-xs font-medium",
        scoreTone(score)
      )}
    >
      Match score: {score}
    </span>
  );
}
