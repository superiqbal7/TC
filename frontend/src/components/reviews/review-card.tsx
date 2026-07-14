import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import type { Review } from "@/lib/api/reviews";

import { StarRatingDisplay } from "@/components/reviews/star-rating-display";

interface ReviewCardProps {
  review: Review;
  showStatus?: boolean;
}

export function ReviewCard({ review, showStatus = false }: ReviewCardProps) {
  return (
    <Card>
      <CardHeader className="space-y-2">
        <div className="flex flex-wrap items-start justify-between gap-3">
          <div>
            <CardTitle className="text-base">{review.title || "Customer review"}</CardTitle>
            <p className="text-xs text-muted-foreground">
              by {review.reviewer_name || "Customer"} • {new Date(review.created_at).toLocaleDateString()}
            </p>
          </div>
          <StarRatingDisplay rating={review.rating} showValue={false} />
        </div>
        {showStatus ? (
          <p className="text-xs text-muted-foreground">
            Status: <span className="font-medium capitalize">{review.status}</span>
          </p>
        ) : null}
      </CardHeader>
      <CardContent className="space-y-2 text-sm">
        <p className="text-muted-foreground">{review.comment}</p>
        {review.tradie_business_name ? (
          <p>
            <span className="font-medium">Tradie:</span> {review.tradie_business_name}
          </p>
        ) : null}
        {review.job_title ? (
          <p>
            <span className="font-medium">Job:</span> {review.job_title}
          </p>
        ) : null}
      </CardContent>
    </Card>
  );
}
