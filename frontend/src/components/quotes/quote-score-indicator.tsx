interface QuoteScoreIndicatorProps {
  score?: number;
}

export function QuoteScoreIndicator({ score }: QuoteScoreIndicatorProps) {
  if (typeof score !== "number") {
    return <p className="text-xs text-muted-foreground">Score unavailable</p>;
  }

  const bounded = Math.max(0, Math.min(100, score));

  return (
    <div className="space-y-1">
      <div className="flex items-center justify-between text-xs">
        <span className="font-medium text-foreground">Score</span>
        <span className="font-semibold text-foreground">{bounded.toFixed(1)}</span>
      </div>
      <div className="h-2 overflow-hidden rounded-full bg-muted">
        <div
          className="h-full rounded-full bg-primary transition-all"
          style={{ width: `${bounded}%` }}
        />
      </div>
    </div>
  );
}
