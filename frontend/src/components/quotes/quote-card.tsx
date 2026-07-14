import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import type { Quote } from "@/lib/api/quotes";

import { QuoteStatusBadge } from "@/components/quotes/quote-status-badge";

interface QuoteCardProps {
  quote: Quote;
  showActions?: boolean;
  isActing?: boolean;
  onAccept?: (quoteID: string) => void;
  onReject?: (quoteID: string) => void;
}

export function QuoteCard({
  quote,
  showActions = false,
  isActing = false,
  onAccept,
  onReject,
}: QuoteCardProps) {
  const isActionable = quote.status === "submitted";

  return (
    <Card>
      <CardHeader className="space-y-2">
        <div className="flex items-start justify-between gap-3">
          <div>
            <CardTitle className="text-base">
              {quote.tradie_business_name || "Tradie quote"}
            </CardTitle>
            <p className="text-xs text-muted-foreground">
              {quote.tradie_rating ? `Rating ${quote.tradie_rating.toFixed(1)}` : "No rating yet"}
            </p>
          </div>
          <QuoteStatusBadge status={quote.status} />
        </div>
        <p className="text-2xl font-semibold">{formatAUD(quote.amount)}</p>
      </CardHeader>

      <CardContent className="space-y-3 text-sm">
        <p className="text-muted-foreground">
          {quote.message || "No additional message provided."}
        </p>
        <p>
          <span className="font-medium">Timeline:</span> {quote.estimated_timeline}
        </p>

        {showActions ? (
          <div className="flex flex-wrap gap-2 pt-2">
            <Button
              type="button"
              disabled={!isActionable || isActing || !onAccept}
              onClick={() => onAccept?.(quote.id)}
            >
              {isActing ? "Updating..." : "Accept"}
            </Button>
            <Button
              type="button"
              variant="outline"
              disabled={!isActionable || isActing || !onReject}
              onClick={() => onReject?.(quote.id)}
            >
              {isActing ? "Updating..." : "Reject"}
            </Button>
          </div>
        ) : null}
      </CardContent>
    </Card>
  );
}

function formatAUD(amount: number) {
  return new Intl.NumberFormat("en-AU", {
    style: "currency",
    currency: "AUD",
    maximumFractionDigits: 2,
  }).format(amount);
}
