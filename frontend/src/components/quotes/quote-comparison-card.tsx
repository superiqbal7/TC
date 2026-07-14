import type { QuoteComparisonRow } from "@/lib/api/quotes";

import { QuoteBadge } from "@/components/quotes/quote-badge";
import { QuoteScoreIndicator } from "@/components/quotes/quote-score-indicator";
import { QuoteStatusBadge } from "@/components/quotes/quote-status-badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";

interface QuoteComparisonCardProps {
  item: QuoteComparisonRow;
  isRecommended?: boolean;
  isActing?: boolean;
  onAccept: (quoteID: string) => void;
  onReject: (quoteID: string) => void;
}

export function QuoteComparisonCard({
  item,
  isRecommended = false,
  isActing = false,
  onAccept,
  onReject,
}: QuoteComparisonCardProps) {
  const canAccept = item.status === "submitted";
  const canReject = item.status === "submitted" || item.status === "accepted";
  const insightLabels = Array.from(
    new Set([...(isRecommended ? ["Recommended"] : []), ...(item.insights ?? [])])
  );

  return (
    <Card className={isRecommended ? "border-blue-300 shadow-[var(--soft-shadow)]" : undefined}>
      <CardHeader className="space-y-2">
        <div className="flex flex-wrap items-start justify-between gap-2">
          <div>
            <CardTitle className="text-base">{item.tradie_name}</CardTitle>
            <p className="text-xs text-muted-foreground">
              {item.distance_km.toFixed(1)} km • {item.response_time_minutes} min response
            </p>
          </div>
          <QuoteStatusBadge status={item.status} />
        </div>

        <div className="flex flex-wrap items-center gap-2">
          {insightLabels.map((insight) => (
            <QuoteBadge key={`${item.quote_id}-${insight}`} label={insight} />
          ))}
        </div>
      </CardHeader>

      <CardContent className="space-y-3 text-sm">
        <p className="text-2xl font-semibold text-foreground">
          ${Number(item.price).toLocaleString()}
        </p>
        <p className="text-muted-foreground">Rating: {item.rating.toFixed(1)}★</p>
        <p className="text-muted-foreground">Completion rate: {item.completion_rate.toFixed(1)}%</p>

        <QuoteScoreIndicator score={item.score} />

        <div className="flex flex-wrap gap-2 pt-1">
          <Button
            type="button"
            size="sm"
            variant="cta"
            disabled={isActing || !canAccept}
            onClick={() => onAccept(item.quote_id)}
          >
            {isActing ? "Saving..." : "Hire"}
          </Button>
          <Button
            type="button"
            size="sm"
            variant="outline"
            disabled={isActing || !canReject}
            onClick={() => onReject(item.quote_id)}
          >
            Reject
          </Button>
        </div>
      </CardContent>
    </Card>
  );
}
