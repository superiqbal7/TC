"use client";

import { use, useEffect, useState } from "react";

import { EmptyStateCard } from "@/components/feedback/empty-state-card";
import { ErrorMessage } from "@/components/feedback/error-message";
import { CardSkeleton, PageLoadingIndicator } from "@/components/feedback/loading-skeleton";
import { PageContainer } from "@/components/layout/page-container";
import { PageHeader } from "@/components/layout/page-header";
import { RatingSummaryCard } from "@/components/reviews/rating-summary";
import { ReviewList } from "@/components/reviews/review-list";
import { FeaturedBadge } from "@/components/admin/featured-badge";
import { VerificationBadge } from "@/components/admin/verification-badge";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { APIClientError } from "@/lib/api/client";
import {
  getTradieRatingSummary,
  getTradieReviews,
  type RatingSummary,
  type Review,
} from "@/lib/api/reviews";
import { getTradieById, type TradieProfile } from "@/lib/api/tradies";

interface TradieDetailPageProps {
  params: Promise<{ id: string }>;
}

export default function TradieDetailPage({ params }: TradieDetailPageProps) {
  const { id: tradieID } = use(params);
  const [tradie, setTradie] = useState<TradieProfile | null>(null);
  const [summary, setSummary] = useState<RatingSummary | null>(null);
  const [reviews, setReviews] = useState<Review[]>([]);
  const [isLoading, setIsLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let isActive = true;

    async function load() {
      setIsLoading(true);
      setError(null);

      try {
        const [tradieResponse, summaryResponse, reviewsResponse] = await Promise.all([
          getTradieById(tradieID),
          getTradieRatingSummary(tradieID),
          getTradieReviews(tradieID, 1, 20),
        ]);

        if (!isActive) {
          return;
        }

        setTradie(tradieResponse.data);
        setSummary(summaryResponse.data);
        setReviews(reviewsResponse.data.items);
      } catch (loadError) {
        if (!isActive) {
          return;
        }

        if (loadError instanceof APIClientError) {
          setError(loadError.message);
        } else {
          setError("Failed to load tradie profile.");
        }
      } finally {
        if (isActive) {
          setIsLoading(false);
        }
      }
    }

    load();
    return () => {
      isActive = false;
    };
  }, [tradieID]);

  return (
    <PageContainer className="space-y-6">
      <PageHeader
        title={tradie ? tradie.business_name : `Tradie Profile: ${tradieID}`}
        description="Tradie details, rating summary, and customer reviews."
      />

      {isLoading ? <PageLoadingIndicator label="Loading tradie profile..." /> : null}
      {error ? <ErrorMessage message={error} /> : null}

      {isLoading ? <CardSkeleton lines={5} /> : null}

      {tradie ? (
        <>
          <div className="grid gap-4 lg:grid-cols-[2fr_1fr]">
            <Card>
              <CardHeader>
                <CardTitle>{tradie.business_name}</CardTitle>
              </CardHeader>
              <CardContent className="space-y-4">
                <p className="text-sm text-muted-foreground">
                  {tradie.description || "No description available."}
                </p>

                <div className="flex items-center gap-2">
                  <VerificationBadge status={tradie.verification_status} />
                  <FeaturedBadge isFeatured={tradie.is_featured} />
                </div>

                <div className="space-y-1 text-sm">
                  <p>
                    <span className="font-medium">Phone:</span> {tradie.phone || "Not provided"}
                  </p>
                  <p>
                    <span className="font-medium">Website:</span> {tradie.website || "Not provided"}
                  </p>
                  <p>
                    <span className="font-medium">Rating:</span> {tradie.rating.toFixed(1)} ({tradie.review_count} review{tradie.review_count === 1 ? "" : "s"})
                  </p>
                </div>

                <div>
                  <p className="text-sm font-medium">Categories</p>
                  {tradie.categories.length > 0 ? (
                    <div className="mt-2 flex flex-wrap gap-2">
                      {tradie.categories.map((category) => (
                        <span
                          key={category.id}
                          className="rounded-full border bg-muted/40 px-2 py-1 text-xs"
                        >
                          {category.name}
                        </span>
                      ))}
                    </div>
                  ) : (
                    <p className="text-sm text-muted-foreground">No categories assigned.</p>
                  )}
                </div>

                <div>
                  <p className="text-sm font-medium">Service Areas</p>
                  {tradie.service_areas.length > 0 ? (
                    <div className="mt-2 flex flex-wrap gap-2">
                      {tradie.service_areas.map((area, index) => (
                        <span
                          key={`${area.city}-${area.postcode}-${index}`}
                          className="rounded-full border bg-background px-2 py-1 text-xs"
                        >
                          {area.city} ({area.postcode})
                        </span>
                      ))}
                    </div>
                  ) : (
                    <p className="text-sm text-muted-foreground">No service areas defined.</p>
                  )}
                </div>
              </CardContent>
            </Card>

            {summary ? <RatingSummaryCard summary={summary} /> : null}
          </div>

          <Card>
            <CardHeader>
              <CardTitle>Customer Reviews</CardTitle>
            </CardHeader>
            <CardContent>
              <ReviewList reviews={reviews} />
            </CardContent>
          </Card>
        </>
      ) : (
        !isLoading && (
          <EmptyStateCard
            title="Tradie profile not found"
            description="This tradie listing is unavailable or has been removed."
            ctaLabel="Back to tradie listings"
            ctaHref="/tradies"
          />
        )
      )}
    </PageContainer>
  );
}
