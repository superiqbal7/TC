"use client";

import { useCallback, useEffect, useState } from "react";

import { EmptyStateCard } from "@/components/feedback/empty-state-card";
import { ErrorMessage } from "@/components/feedback/error-message";
import { PageLoadingIndicator } from "@/components/feedback/loading-skeleton";
import { PageHeader } from "@/components/layout/page-header";
import { ReviewCard } from "@/components/reviews/review-card";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { useAuth } from "@/hooks/use-auth";
import { APIClientError } from "@/lib/api/client";
import {
  getAdminReviews,
  hideReview,
  publishReview,
  type Review,
  type ReviewStatus,
} from "@/lib/api/admin";

const statusOptions: Array<{ label: string; value: "all" | ReviewStatus }> = [
  { label: "All", value: "all" },
  { label: "Published", value: "published" },
  { label: "Hidden", value: "hidden" },
  { label: "Flagged", value: "flagged" },
];

export default function AdminReviewsPage() {
  const { session } = useAuth();
  const token = session?.token;

  const [reviews, setReviews] = useState<Review[]>([]);
  const [selectedStatus, setSelectedStatus] = useState<"all" | ReviewStatus>("all");
  const [isLoading, setIsLoading] = useState(true);
  const [isUpdatingID, setIsUpdatingID] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);

  const loadReviews = useCallback(async () => {
    if (!token) {
      return;
    }
    const authToken = token;

    setIsLoading(true);
    setError(null);

    try {
      const response = await getAdminReviews(
        authToken,
        selectedStatus === "all" ? undefined : selectedStatus,
        1,
        100
      );
      setReviews(response.data.items);
    } catch (loadError) {
      if (loadError instanceof APIClientError) {
        setError(loadError.message);
      } else {
        setError("Failed to load reviews.");
      }
    } finally {
      setIsLoading(false);
    }
  }, [selectedStatus, token]);

  useEffect(() => {
    loadReviews();
  }, [loadReviews]);

  const updateReviewStatus = async (reviewID: string, action: "hide" | "publish") => {
    if (!token) {
      setError("You must be logged in as admin to moderate reviews.");
      return;
    }

    setIsUpdatingID(reviewID);
    setError(null);

    try {
      if (action === "hide") {
        await hideReview(reviewID, token);
      } else {
        await publishReview(reviewID, token);
      }
      await loadReviews();
    } catch (updateError) {
      if (updateError instanceof APIClientError) {
        setError(updateError.message);
      } else {
        setError("Failed to update review status.");
      }
    } finally {
      setIsUpdatingID(null);
    }
  };

  return (
    <div className="space-y-6">
      <PageHeader
        title="Review Moderation"
        description="Review customer feedback and moderate visibility states."
      />

      {error ? <ErrorMessage message={error} onRetry={loadReviews} /> : null}

      <Card>
        <CardHeader>
          <CardTitle>Filters</CardTitle>
        </CardHeader>
        <CardContent>
          <label htmlFor="review-status" className="text-sm font-medium">
            Status
          </label>
          <select
            id="review-status"
            className="mt-2 flex h-9 w-full max-w-xs rounded-md border border-input bg-background px-3 py-1 text-sm shadow-xs outline-none focus-visible:border-ring focus-visible:ring-[3px] focus-visible:ring-ring/50"
            value={selectedStatus}
            onChange={(event) => setSelectedStatus(event.target.value as "all" | ReviewStatus)}
          >
            {statusOptions.map((option) => (
              <option key={option.value} value={option.value}>
                {option.label}
              </option>
            ))}
          </select>
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle>Reviews</CardTitle>
        </CardHeader>
        <CardContent className="space-y-4">
          {isLoading ? <PageLoadingIndicator label="Loading reviews..." /> : null}

          {!isLoading && reviews.length === 0 ? (
            <EmptyStateCard
              title="No reviews for this filter"
              description="Try switching the moderation status filter to view other reviews."
            />
          ) : null}

          {reviews.map((review) => (
            <div key={review.id} className="space-y-3 rounded-md border border-border p-3">
              <ReviewCard review={review} showStatus />

              <div className="flex flex-wrap gap-2">
                <Button
                  type="button"
                  variant="outline"
                  disabled={isUpdatingID === review.id || review.status === "published"}
                  onClick={() => updateReviewStatus(review.id, "publish")}
                >
                  {isUpdatingID === review.id ? "Updating..." : "Publish"}
                </Button>
                <Button
                  type="button"
                  variant="outline"
                  disabled={isUpdatingID === review.id || review.status === "hidden"}
                  onClick={() => updateReviewStatus(review.id, "hide")}
                >
                  {isUpdatingID === review.id ? "Updating..." : "Hide"}
                </Button>
              </div>
            </div>
          ))}
        </CardContent>
      </Card>
    </div>
  );
}
