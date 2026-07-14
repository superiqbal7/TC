import { LeadPriorityBadge } from "@/components/leads/lead-priority-badge";

interface LeadScoreCardProps {
  score: number;
}

export function LeadScoreCard({ score }: LeadScoreCardProps) {
  return (
    <div className="rounded-xl border border-border bg-card p-4 shadow-[var(--soft-shadow)]">
      <div className="flex items-start justify-between gap-3">
        <div>
          <p className="text-xs font-semibold uppercase tracking-wide text-muted-foreground">
            Lead score
          </p>
          <p className="text-2xl font-semibold text-foreground">{score}%</p>
        </div>
        <LeadPriorityBadge score={score} />
      </div>
      <div className="mt-3 h-2 rounded-full bg-muted">
        <div className="h-full rounded-full bg-primary transition-[width] duration-300" style={{ width: `${Math.min(Math.max(score, 0), 100)}%` }} />
      </div>
    </div>
  );
}
