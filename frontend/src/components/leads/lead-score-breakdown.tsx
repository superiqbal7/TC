import type { ScoreBreakdown } from "@/lib/api/matching";

interface LeadScoreBreakdownProps {
  breakdown: ScoreBreakdown;
}

const maxByKey: Array<{ key: keyof ScoreBreakdown; label: string; max: number }> = [
  { key: "category_fit", label: "Category fit", max: 35 },
  { key: "location_fit", label: "Location fit", max: 25 },
  { key: "rating_fit", label: "Rating", max: 15 },
  { key: "response_fit", label: "Response speed", max: 10 },
  { key: "availability_fit", label: "Availability", max: 10 },
  { key: "verification_fit", label: "Verification", max: 5 },
];

export function LeadScoreBreakdown({ breakdown }: LeadScoreBreakdownProps) {
  return (
    <div className="rounded-xl border border-border bg-card p-4 shadow-[var(--soft-shadow)]">
      <p className="text-sm font-semibold text-foreground">Score breakdown</p>
      <div className="mt-3 space-y-3">
        {maxByKey.map((item) => {
          const value = breakdown[item.key] ?? 0;
          const percentage = Math.round((Math.max(value, 0) / item.max) * 100);

          return (
            <div key={item.key}>
              <div className="mb-1 flex items-center justify-between text-xs text-muted-foreground">
                <span>{item.label}</span>
                <span className="font-medium text-foreground">
                  {value}/{item.max}
                </span>
              </div>
              <div className="h-1.5 rounded-full bg-muted">
                <div
                  className="h-full rounded-full bg-primary"
                  style={{ width: `${Math.min(percentage, 100)}%` }}
                />
              </div>
            </div>
          );
        })}
      </div>
    </div>
  );
}
