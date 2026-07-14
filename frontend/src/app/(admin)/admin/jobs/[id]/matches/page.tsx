"use client";

import { use, useEffect, useState } from "react";
import Link from "next/link";

import { EmptyStateCard } from "@/components/feedback/empty-state-card";
import { ErrorMessage } from "@/components/feedback/error-message";
import { CardSkeleton, PageLoadingIndicator } from "@/components/feedback/loading-skeleton";
import { LeadReasonList } from "@/components/leads/lead-reason-list";
import { LeadScoreBreakdown } from "@/components/leads/lead-score-breakdown";
import { LeadScoreCard } from "@/components/leads/lead-score-card";
import { PageHeader } from "@/components/layout/page-header";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { useAuth } from "@/hooks/use-auth";
import { getAdminJobById, type AdminJob } from "@/lib/api/admin";
import { APIClientError } from "@/lib/api/client";
import { getAdminJobLeadMatches, type JobMatchForCustomer } from "@/lib/api/matching";
import { useFeatureFlag } from "@/lib/feature-flags";

interface AdminJobLeadMatchesPageProps {
  params: Promise<{ id: string }>;
}

export default function AdminJobLeadMatchesPage({ params }: AdminJobLeadMatchesPageProps) {
  const { id: jobID } = use(params);
  const { session } = useAuth();
  const token = session?.token;
  const smartLeadMatchingEnabled = useFeatureFlag("smart_lead_matching", false);

  const [job, setJob] = useState<AdminJob | null>(null);
  const [matches, setMatches] = useState<JobMatchForCustomer[]>([]);
  const [isLoading, setIsLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (!token) {
      return;
    }
    const authToken = token;
    let isActive = true;

    async function loadData() {
      setIsLoading(true);
      setError(null);
      try {
        const [jobResponse, matchesResponse] = await Promise.all([
          getAdminJobById(jobID, authToken),
          getAdminJobLeadMatches(jobID, authToken),
        ]);

        if (!isActive) {
          return;
        }
        setJob(jobResponse.data);
        setMatches(matchesResponse.data.items);
      } catch (loadError) {
        if (!isActive) {
          return;
        }

        if (loadError instanceof APIClientError) {
          setError(loadError.message);
        } else {
          setError("Failed to load lead match diagnostics.");
        }
      } finally {
        if (isActive) {
          setIsLoading(false);
        }
      }
    }

    loadData();
    return () => {
      isActive = false;
    };
  }, [jobID, token]);

  return (
    <div className="space-y-6">
      <PageHeader
        title={job ? `Lead Matches · ${job.title}` : "Lead Matches"}
        description="Admin diagnostics for scored tradie routing on this job."
      />

      {error ? <ErrorMessage message={error} /> : null}

      {isLoading ? (
        <>
          <PageLoadingIndicator label="Loading lead matches..." />
          <CardSkeleton lines={4} />
        </>
      ) : null}

      {!isLoading && job ? (
        <Card>
          <CardHeader>
            <CardTitle>Job context</CardTitle>
          </CardHeader>
          <CardContent className="text-sm text-muted-foreground">
            <p>
              {job.category_name} · {job.suburb} {job.postcode} · {job.status}
            </p>
            <p className="mt-1">Customer: {job.customer_name}</p>
          </CardContent>
        </Card>
      ) : null}

      {!isLoading && matches.length === 0 ? (
        <EmptyStateCard
          title="No lead matches found"
          description="No tradie candidates have been routed to this job yet."
          ctaLabel="Back to jobs"
          ctaHref="/admin/jobs"
        />
      ) : null}

      {!isLoading && matches.length > 0 ? (
        <div className="grid gap-4">
          {matches.map((match) => (
            <Card key={match.id}>
              <CardHeader className="flex flex-col gap-2 sm:flex-row sm:items-start sm:justify-between">
                <div>
                  <CardTitle className="text-base">{match.tradie.business_name}</CardTitle>
                  <p className="text-xs text-muted-foreground">
                    Tradie ID: {match.tradie.id} · Rating {match.tradie.rating.toFixed(1)}
                  </p>
                </div>
                <div className="w-full sm:w-[220px]">
                  <LeadScoreCard score={match.lead_score || match.match_score} />
                </div>
              </CardHeader>
              <CardContent className="space-y-3">
                <LeadReasonList reason={match.lead_reason || match.match_reason} />
                {smartLeadMatchingEnabled ? (
                  <LeadScoreBreakdown breakdown={match.score_breakdown} />
                ) : null}
              </CardContent>
            </Card>
          ))}
        </div>
      ) : null}

      <Link
        href="/admin/jobs"
        className="inline-flex rounded-lg border border-border px-3 py-1.5 text-sm font-medium text-foreground transition-colors hover:bg-secondary"
      >
        Back to jobs
      </Link>
    </div>
  );
}
