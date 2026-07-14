import { EmptyStateCard } from "@/components/feedback/empty-state-card";
import { ReviewCard } from "@/components/reviews/review-card";
import { ReviewForm } from "@/components/reviews/review-form";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import type { CreateReviewInput, Review } from "@/lib/api/reviews";

interface ReviewSubmissionCardProps {
  jobID: string;
  canSubmit: boolean;
  existingReview: Review | null;
  isSubmitting: boolean;
  onSubmit: (payload: CreateReviewInput) => Promise<void>;
}

export function ReviewSubmissionCard({
  jobID,
  canSubmit,
  existingReview,
  isSubmitting,
  onSubmit,
}: ReviewSubmissionCardProps) {
  return (
    <Card>
      <CardHeader>
        <CardTitle>Review This Engagement</CardTitle>
      </CardHeader>
      <CardContent className="space-y-4">
        {existingReview ? (
          <div className="space-y-2">
            <p className="text-sm text-muted-foreground">
              You already submitted a review for this completed job.
            </p>
            <ReviewCard review={existingReview} />
          </div>
        ) : canSubmit ? (
          <ReviewForm jobID={jobID} isSubmitting={isSubmitting} onSubmit={onSubmit} />
        ) : (
          <EmptyStateCard
            title="Review not available yet"
            description="Reviews become available after the job is completed with an accepted quote."
          />
        )}
      </CardContent>
    </Card>
  );
}
