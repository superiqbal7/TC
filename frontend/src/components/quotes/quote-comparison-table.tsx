import type { QuoteComparison } from "@/lib/api/quotes";

import { QuoteBadge } from "@/components/quotes/quote-badge";
import { QuoteComparisonCard } from "@/components/quotes/quote-comparison-card";
import { QuoteScoreIndicator } from "@/components/quotes/quote-score-indicator";
import { QuoteStatusBadge } from "@/components/quotes/quote-status-badge";
import { Button } from "@/components/ui/button";

interface QuoteComparisonTableProps {
  comparison: QuoteComparison;
  isActingQuoteID?: string | null;
  onAcceptQuote: (quoteID: string) => void;
  onRejectQuote: (quoteID: string) => void;
}

export function QuoteComparisonTable({
  comparison,
  isActingQuoteID,
  onAcceptQuote,
  onRejectQuote,
}: QuoteComparisonTableProps) {
  if (comparison.quotes.length === 0) {
    return (
      <p className="text-sm text-muted-foreground">
        No quotes received yet. Check back soon after matched tradies review your job.
      </p>
    );
  }

  return (
    <div className="space-y-4">
      <div className="hidden overflow-x-auto rounded-xl border border-border lg:block">
        <table className="min-w-full divide-y divide-border text-sm">
          <thead className="bg-muted/40">
            <tr>
              <th className="px-4 py-2.5 text-left font-semibold">Tradie</th>
              <th className="px-4 py-2.5 text-left font-semibold">Price</th>
              <th className="px-4 py-2.5 text-left font-semibold">Rating</th>
              <th className="px-4 py-2.5 text-left font-semibold">Distance</th>
              <th className="px-4 py-2.5 text-left font-semibold">Response</th>
              <th className="px-4 py-2.5 text-left font-semibold">Score</th>
              <th className="px-4 py-2.5 text-left font-semibold">Insights</th>
              <th className="px-4 py-2.5 text-left font-semibold">Status</th>
              <th className="px-4 py-2.5 text-left font-semibold">Action</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-border bg-card">
            {comparison.quotes.map((item) => {
              const isRecommended = comparison.recommended_quote_id === item.quote_id;
              const isActing = isActingQuoteID === item.quote_id;
              const canAccept = item.status === "submitted";
              const canReject = item.status === "submitted" || item.status === "accepted";
              const insightLabels = Array.from(
                new Set([...(isRecommended ? ["Recommended"] : []), ...(item.insights ?? [])])
              );

              return (
                <tr key={item.quote_id} className="align-top transition-colors hover:bg-muted/35">
                  <td className="px-4 py-3">
                    <p className="font-semibold text-foreground">{item.tradie_name}</p>
                    <p className="text-xs text-muted-foreground">
                      Completion: {item.completion_rate.toFixed(1)}%
                    </p>
                  </td>
                  <td className="px-4 py-3 font-semibold text-foreground">
                    ${Number(item.price).toLocaleString()}
                  </td>
                  <td className="px-4 py-3 text-muted-foreground">{item.rating.toFixed(1)}★</td>
                  <td className="px-4 py-3 text-muted-foreground">{item.distance_km.toFixed(1)} km</td>
                  <td className="px-4 py-3 text-muted-foreground">{item.response_time_minutes} min</td>
                  <td className="min-w-[170px] px-4 py-3">
                    <QuoteScoreIndicator score={item.score} />
                  </td>
                  <td className="min-w-[180px] px-4 py-3">
                    <div className="flex flex-wrap gap-1.5">
                      {insightLabels.map((insight) => (
                        <QuoteBadge key={`${item.quote_id}-${insight}`} label={insight} />
                      ))}
                    </div>
                  </td>
                  <td className="px-4 py-3">
                    <QuoteStatusBadge status={item.status} />
                  </td>
                  <td className="px-4 py-3">
                    <div className="flex flex-wrap gap-2">
                      <Button
                        type="button"
                        size="sm"
                        variant="cta"
                        disabled={isActing || !canAccept}
                        onClick={() => onAcceptQuote(item.quote_id)}
                      >
                        {isActing ? "Saving..." : "Hire"}
                      </Button>
                      <Button
                        type="button"
                        size="sm"
                        variant="outline"
                        disabled={isActing || !canReject}
                        onClick={() => onRejectQuote(item.quote_id)}
                      >
                        Reject
                      </Button>
                    </div>
                  </td>
                </tr>
              );
            })}
          </tbody>
        </table>
      </div>

      <div className="grid gap-3 lg:hidden">
        {comparison.quotes.map((item) => (
          <QuoteComparisonCard
            key={item.quote_id}
            item={item}
            isRecommended={comparison.recommended_quote_id === item.quote_id}
            isActing={isActingQuoteID === item.quote_id}
            onAccept={onAcceptQuote}
            onReject={onRejectQuote}
          />
        ))}
      </div>
    </div>
  );
}
