import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import type { RatingSummary } from "@/lib/api/reviews";

import { StarRatingDisplay } from "@/components/reviews/star-rating-display";

interface RatingSummaryProps {
  summary: RatingSummary;
}

export function RatingSummaryCard({ summary }: RatingSummaryProps) {
  return (
    <Card>
      <CardHeader>
        <CardTitle>Rating Summary</CardTitle>
      </CardHeader>
      <CardContent className="space-y-2">
        <StarRatingDisplay rating={summary.average_rating} />
        <p className="text-sm text-muted-foreground">
          {summary.review_count} review{summary.review_count === 1 ? "" : "s"} published
        </p>
      </CardContent>
    </Card>
  );
}
