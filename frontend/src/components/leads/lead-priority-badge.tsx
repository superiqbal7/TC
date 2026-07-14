import { cn } from "@/lib/utils";

interface LeadPriorityBadgeProps {
  score: number;
}

function getPriority(score: number) {
  if (score >= 85) {
    return {
      label: "High priority",
      className: "border-emerald-200 bg-emerald-50 text-emerald-700",
    };
  }
  if (score >= 70) {
    return {
      label: "Medium priority",
      className: "border-amber-200 bg-amber-50 text-amber-700",
    };
  }
  return {
    label: "Standard",
    className: "border-slate-200 bg-slate-100 text-slate-700",
  };
}

export function LeadPriorityBadge({ score }: LeadPriorityBadgeProps) {
  const priority = getPriority(score);
  return (
    <span
      className={cn(
        "inline-flex items-center rounded-full border px-2.5 py-1 text-xs font-semibold",
        priority.className
      )}
    >
      {priority.label}
    </span>
  );
}
