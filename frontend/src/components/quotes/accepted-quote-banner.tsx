import { Card, CardContent } from "@/components/ui/card";
import type { Quote } from "@/lib/api/quotes";

import { QuoteStatusBadge } from "@/components/quotes/quote-status-badge";

interface AcceptedQuoteBannerProps {
  quote: Quote;
}

export function AcceptedQuoteBanner({ quote }: AcceptedQuoteBannerProps) {
  return (
    <Card className="border-emerald-300 bg-emerald-50/60">
      <CardContent className="flex flex-col gap-2 pt-6 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <p className="text-sm font-semibold text-emerald-900">Quote accepted</p>
          <p className="text-sm text-emerald-900/80">
            {quote.tradie_business_name || "Selected tradie"} accepted at {formatAUD(quote.amount)}
            . Timeline: {quote.estimated_timeline}.
          </p>
        </div>
        <QuoteStatusBadge status={quote.status} />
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
