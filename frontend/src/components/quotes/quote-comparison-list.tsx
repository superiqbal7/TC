import type { Quote } from "@/lib/api/quotes";

import { Button } from "@/components/ui/button";
import { QuoteStatusBadge } from "@/components/quotes/quote-status-badge";

interface QuoteComparisonListProps {
  quotes: Quote[];
  isActingQuoteID?: string | null;
  onAcceptQuote: (quoteID: string) => void;
  onRejectQuote: (quoteID: string) => void;
}

export function QuoteComparisonList({
  quotes,
  isActingQuoteID,
  onAcceptQuote,
  onRejectQuote,
}: QuoteComparisonListProps) {
  if (quotes.length === 0) {
    return (
      <p className="text-sm text-muted-foreground">
        No quotes received yet. Check back soon after matched tradies review your job.
      </p>
    );
  }

  return (
    <div className="overflow-x-auto rounded-xl border border-border">
      <table className="min-w-full divide-y divide-border text-sm">
        <thead className="bg-muted/40">
          <tr>
            <th className="px-4 py-2.5 text-left font-semibold">Tradie</th>
            <th className="px-4 py-2.5 text-left font-semibold">Rating</th>
            <th className="px-4 py-2.5 text-left font-semibold">Price</th>
            <th className="px-4 py-2.5 text-left font-semibold">Timeline</th>
            <th className="px-4 py-2.5 text-left font-semibold">Response time</th>
            <th className="px-4 py-2.5 text-left font-semibold">Status</th>
            <th className="px-4 py-2.5 text-left font-semibold">Action</th>
          </tr>
        </thead>
        <tbody className="divide-y divide-border bg-card">
          {quotes.map((quote) => {
            const isActing = isActingQuoteID === quote.id;
            const canAccept = quote.status === "submitted";
            const canReject = quote.status === "submitted" || quote.status === "accepted";

            return (
              <tr key={quote.id} className="transition-colors hover:bg-muted/35">
                <td className="px-4 py-3">
                  <p className="font-semibold text-foreground">
                    {quote.tradie_business_name || "Tradie"}
                  </p>
                  <p className="line-clamp-1 text-xs text-muted-foreground">{quote.message}</p>
                </td>
                <td className="px-4 py-3 text-muted-foreground">
                  {quote.tradie_rating ? quote.tradie_rating.toFixed(1) : "N/A"}
                </td>
                <td className="px-4 py-3 font-semibold text-foreground">
                  ${Number(quote.amount).toLocaleString()}
                </td>
                <td className="px-4 py-3 text-muted-foreground">{quote.estimated_timeline}</td>
                <td className="px-4 py-3 text-muted-foreground">
                  {formatResponseAge(quote.created_at)}
                </td>
                <td className="px-4 py-3">
                  <QuoteStatusBadge status={quote.status} />
                </td>
                <td className="px-4 py-3">
                  <div className="flex flex-wrap gap-2">
                    <Button
                      type="button"
                      size="sm"
                      variant="cta"
                      disabled={isActing || !canAccept}
                      onClick={() => onAcceptQuote(quote.id)}
                    >
                      {isActing ? "Saving..." : "Hire"}
                    </Button>
                    <Button
                      type="button"
                      size="sm"
                      variant="outline"
                      disabled={isActing || !canReject}
                      onClick={() => onRejectQuote(quote.id)}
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
  );
}

function formatResponseAge(createdAt: string) {
  const created = Date.parse(createdAt);
  if (Number.isNaN(created)) {
    return "Unknown";
  }
  const elapsed = Math.max(1, Math.floor((Date.now() - created) / (1000 * 60 * 60)));
  if (elapsed < 24) {
    return `${elapsed}h ago`;
  }
  return `${Math.floor(elapsed / 24)}d ago`;
}
