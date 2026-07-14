import type { Review } from "@/lib/api/reviews";

import { ReviewCard } from "@/components/reviews/review-card";

interface ReviewListProps {
  reviews: Review[];
  emptyMessage?: string;
}

export function ReviewList({
  reviews,
  emptyMessage = "No reviews published yet.",
}: ReviewListProps) {
  if (reviews.length === 0) {
    return <p className="text-sm text-muted-foreground">{emptyMessage}</p>;
  }

  return (
    <div className="space-y-4">
      {reviews.map((review) => (
        <ReviewCard key={review.id} review={review} />
      ))}
    </div>
  );
}
