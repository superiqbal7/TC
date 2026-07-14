"use client";

import { use, useCallback, useEffect, useMemo, useState } from "react";

import { EmptyStateCard } from "@/components/feedback/empty-state-card";
import { ErrorMessage } from "@/components/feedback/error-message";
import { CardSkeleton, PageLoadingIndicator } from "@/components/feedback/loading-skeleton";
import { JobDetailsCard } from "@/components/jobs/job-details-card";
import { JobForm, type JobFormSubmitPayload } from "@/components/jobs/job-form";
import { MatchedTradieCard } from "@/components/jobs/matched-tradie-card";
import { PageHeader } from "@/components/layout/page-header";
import { AcceptedQuoteBanner } from "@/components/quotes/accepted-quote-banner";
import { QuoteComparisonList } from "@/components/quotes/quote-comparison-list";
import { QuoteComparisonTable } from "@/components/quotes/quote-comparison-table";
import { ReviewSubmissionCard } from "@/components/reviews/review-submission-card";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { useAuth } from "@/hooks/use-auth";
import { getCategories, type Category } from "@/lib/api/categories";
import { APIClientError } from "@/lib/api/client";
import { getJobById, updateJob, type Job } from "@/lib/api/jobs";
import { getJobLeadMatches, type JobMatchForCustomer } from "@/lib/api/matching";
import {
  acceptQuote,
  getJobQuoteComparison,
  getJobQuotes,
  rejectQuote,
  type Quote,
  type QuoteComparison,
} from "@/lib/api/quotes";
import { createReview, getMyJobReview, type CreateReviewInput, type Review } from "@/lib/api/reviews";

interface CustomerJobDetailPageProps {
  params: Promise<{ id: string }>;
}

export default function CustomerJobDetailPage({ params }: CustomerJobDetailPageProps) {
  const { id: jobID } = use(params);
  const { session } = useAuth();
  const authToken = session?.token;

  const [job, setJob] = useState<Job | null>(null);
  const [matches, setMatches] = useState<JobMatchForCustomer[]>([]);
  const [quotes, setQuotes] = useState<Quote[]>([]);
  const [comparison, setComparison] = useState<QuoteComparison | null>(null);
  const [myReview, setMyReview] = useState<Review | null>(null);
  const [categories, setCategories] = useState<Category[]>([]);
  const [isLoading, setIsLoading] = useState(true);
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [isSubmittingReview, setIsSubmittingReview] = useState(false);
  const [actingQuoteID, setActingQuoteID] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [successMessage, setSuccessMessage] = useState<string | null>(null);

  const acceptedQuote = useMemo(
    () => quotes.find((quote) => quote.status === "accepted") ?? null,
    [quotes]
  );

  const canSubmitReview = Boolean(job?.status === "completed" && acceptedQuote && !myReview);

  const loadJobData = useCallback(async () => {
    if (!authToken) {
      return;
    }
    const token = authToken;

    setIsLoading(true);
    setError(null);

    try {
      const [jobResponse, categoriesResponse, matchesResponse, quotesResponse] = await Promise.all([
        getJobById(jobID, token),
        getCategories(1, 100),
        getJobLeadMatches(jobID, token),
        getJobQuotes(jobID, token),
      ]);

      const loadedJob = jobResponse.data;
      setJob(loadedJob);
      setCategories(categoriesResponse.data.items);
      setMatches(matchesResponse.data.items);
      setQuotes(quotesResponse.data.items);
      setComparison(null);

      try {
        const comparisonResponse = await getJobQuoteComparison(jobID, token);
        setComparison(comparisonResponse.data);
      } catch {
        // Fallback stays on the simple quote list when comparison data is unavailable.
        setComparison(null);
      }

      if (loadedJob.status === "completed") {
        try {
          const myReviewResponse = await getMyJobReview(jobID, token);
          setMyReview(myReviewResponse.data);
        } catch (reviewError) {
          if (
            reviewError instanceof APIClientError &&
            (reviewError.status === 404 || reviewError.status === 409)
          ) {
            setMyReview(null);
          } else if (reviewError instanceof APIClientError) {
            setError(reviewError.message);
          } else {
            setError("Failed to load your review state.");
          }
        }
      } else {
        setMyReview(null);
      }
    } catch (loadError) {
      if (loadError instanceof APIClientError) {
        setError(loadError.message);
      } else {
        setError("Failed to load job details.");
      }
    } finally {
      setIsLoading(false);
    }
  }, [authToken, jobID]);

  useEffect(() => {
    loadJobData();
  }, [loadJobData]);

  const submit = async (values: JobFormSubmitPayload) => {
    if (!authToken) {
      setError("You must be logged in to update jobs.");
      return;
    }

    setIsSubmitting(true);
    setError(null);
    setSuccessMessage(null);

    try {
      const response = await updateJob(jobID, values, authToken);
      setJob(response.data);
      await loadJobData();
      setSuccessMessage("Job updated successfully.");
    } catch (submitError) {
      if (submitError instanceof APIClientError) {
        setError(submitError.message);
      } else {
        setError("Failed to update job.");
      }
    } finally {
      setIsSubmitting(false);
    }
  };

  const runQuoteAction = async (quoteID: string, action: "accept" | "reject") => {
    if (!authToken) {
      setError("You must be logged in to manage quotes.");
      return;
    }

    setActingQuoteID(quoteID);
    setError(null);
    setSuccessMessage(null);

    try {
      if (action === "accept") {
        await acceptQuote(quoteID, authToken);
      } else {
        await rejectQuote(quoteID, authToken);
      }

      await loadJobData();
      setSuccessMessage(action === "accept" ? "Quote accepted." : "Quote rejected.");
    } catch (actionError) {
      if (actionError instanceof APIClientError) {
        setError(actionError.message);
      } else {
        setError("Failed to update quote status.");
      }
    } finally {
      setActingQuoteID(null);
    }
  };

  const submitReview = async (payload: CreateReviewInput) => {
    if (!authToken) {
      setError("You must be logged in to submit reviews.");
      return;
    }

    setIsSubmittingReview(true);
    setError(null);
    setSuccessMessage(null);

    try {
      const response = await createReview(payload, authToken);
      setMyReview(response.data);
      await loadJobData();
      setSuccessMessage("Review submitted successfully.");
    } catch (submitError) {
      if (submitError instanceof APIClientError) {
        setError(submitError.message);
      } else {
        setError("Failed to submit review.");
      }
    } finally {
      setIsSubmittingReview(false);
    }
  };

  return (
    <div className="space-y-6">
      <PageHeader
        title={job ? job.title : `Job ${jobID}`}
        description="View matched tradies, compare quotes, and manage this job."
      />

      {error ? <ErrorMessage message={error} onRetry={loadJobData} /> : null}
      {successMessage ? <p className="text-sm text-emerald-600">{successMessage}</p> : null}

      {isLoading ? (
        <>
          <PageLoadingIndicator label="Loading job details..." />
          <CardSkeleton lines={4} />
        </>
      ) : job ? (
        <>
          {acceptedQuote ? <AcceptedQuoteBanner quote={acceptedQuote} /> : null}

          <JobDetailsCard job={job} />

          <Card>
            <CardHeader>
              <CardTitle>Matched Tradies</CardTitle>
            </CardHeader>
            <CardContent className="space-y-4">
              <p className="text-xs text-muted-foreground">
                We route your job to suitable tradies based on category, location, and marketplace
                fit signals.
              </p>
              {matches.length === 0 ? (
                <EmptyStateCard
                  title="No matched tradies yet"
                  description="Matching runs automatically for open jobs. Check back shortly for new tradie suggestions."
                />
              ) : (
                <div className="grid gap-4 md:grid-cols-2">
                  {matches.map((match) => (
                    <MatchedTradieCard key={match.id} match={match} />
                  ))}
                </div>
              )}
            </CardContent>
          </Card>

          <Card>
            <CardHeader>
              <CardTitle>Received Quotes</CardTitle>
            </CardHeader>
            <CardContent>
              {comparison?.comparison_enabled ? (
                <QuoteComparisonTable
                  comparison={comparison}
                  isActingQuoteID={actingQuoteID}
                  onAcceptQuote={(quoteID) => runQuoteAction(quoteID, "accept")}
                  onRejectQuote={(quoteID) => runQuoteAction(quoteID, "reject")}
                />
              ) : (
                <QuoteComparisonList
                  quotes={quotes}
                  isActingQuoteID={actingQuoteID}
                  onAcceptQuote={(quoteID) => runQuoteAction(quoteID, "accept")}
                  onRejectQuote={(quoteID) => runQuoteAction(quoteID, "reject")}
                />
              )}
            </CardContent>
          </Card>

          {job.status === "completed" ? (
            <ReviewSubmissionCard
              jobID={jobID}
              canSubmit={canSubmitReview}
              existingReview={myReview}
              isSubmitting={isSubmittingReview}
              onSubmit={submitReview}
            />
          ) : null}

          {job.status === "open" ? (
            <Card>
              <CardHeader>
                <CardTitle>Edit Job</CardTitle>
              </CardHeader>
              <CardContent>
                <JobForm
                  categories={categories}
                  initialJob={job}
                  isSubmitting={isSubmitting}
                  includeStatusField
                  submitLabel="Save changes"
                  onSubmit={submit}
                />
              </CardContent>
            </Card>
          ) : (
            <Card>
              <CardContent className="pt-6">
                <p className="text-sm text-muted-foreground">
                  This job is {job.status}. Only open jobs can be edited.
                </p>
              </CardContent>
            </Card>
          )}
        </>
      ) : (
        <EmptyStateCard
          title="Job not found"
          description="This job may have been removed or is not accessible from your account."
          ctaLabel="Back to jobs"
          ctaHref="/customer/jobs"
        />
      )}
    </div>
  );
}
