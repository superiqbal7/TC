interface RecommendedTradesListProps {
  trades: string[];
}

export function RecommendedTradesList({ trades }: RecommendedTradesListProps) {
  if (trades.length === 0) {
    return (
      <p className="text-sm text-muted-foreground">
        No trade recommendations available yet. You can continue manually.
      </p>
    );
  }

  return (
    <div className="flex flex-wrap gap-2">
      {trades.map((trade) => (
        <span
          key={trade}
          className="rounded-full border border-primary/30 bg-primary/10 px-3 py-1 text-xs font-semibold text-primary"
        >
          {trade}
        </span>
      ))}
    </div>
  );
}

