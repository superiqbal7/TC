"use client";

import { use, useEffect, useState } from "react";

import { EmptyStateCard } from "@/components/feedback/empty-state-card";
import { ErrorMessage } from "@/components/feedback/error-message";
import { CardSkeleton, PageLoadingIndicator } from "@/components/feedback/loading-skeleton";
import { LeadReasonList } from "@/components/leads/lead-reason-list";
import { LeadScoreBreakdown } from "@/components/leads/lead-score-breakdown";
import { LeadScoreCard } from "@/components/leads/lead-score-card";
import { PageHeader } from "@/components/layout/page-header";
import { MatchJobDetailsCard } from "@/components/quotes/match-job-details-card";
import { TradieQuotePanel } from "@/components/quotes/tradie-quote-panel";
import { useAuth } from "@/hooks/use-auth";
import { APIClientError } from "@/lib/api/client";
import { getTradieLeadById, type TradieJobMatch } from "@/lib/api/matching";
import { useFeatureFlag } from "@/lib/feature-flags";

interface TradieLeadDetailPageProps {
  params: Promise<{ id: string }>;
}

export default function TradieLeadDetailPage({ params }: TradieLeadDetailPageProps) {
  const { id: leadID } = use(params);
  const { session } = useAuth();
  const authToken = session?.token;
  const smartLeadMatchingEnabled = useFeatureFlag("smart_lead_matching", false);

  const [lead, setLead] = useState<TradieJobMatch | null>(null);
  const [isLoading, setIsLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (!authToken) {
      return;
    }
    const token = authToken;
    let isActive = true;

    async function loadLead() {
      setIsLoading(true);
      setError(null);
      try {
        const response = await getTradieLeadById(leadID, token);
        if (!isActive) {
          return;
        }
        setLead(response.data);
      } catch (loadError) {
        if (!isActive) {
          return;
        }
        if (loadError instanceof APIClientError) {
          setError(loadError.message);
        } else {
          setError("Failed to load lead details.");
        }
      } finally {
        if (isActive) {
          setIsLoading(false);
        }
      }
    }

    loadLead();
    return () => {
      isActive = false;
    };
  }, [authToken, leadID]);

  return (
    <div className="space-y-6">
      <PageHeader
        title={lead ? lead.job.title : `Lead ${leadID}`}
        description="Review fit details, then send your quote for this lead."
      />

      {error ? <ErrorMessage message={error} /> : null}
      {isLoading ? (
        <>
          <PageLoadingIndicator label="Loading lead details..." />
          <CardSkeleton lines={4} />
        </>
      ) : null}

      {lead ? (
        <>
          <LeadScoreCard score={lead.lead_score || lead.match_score} />
          <LeadReasonList reason={lead.lead_reason || lead.match_reason} />
          {smartLeadMatchingEnabled ? (
            <LeadScoreBreakdown breakdown={lead.score_breakdown} />
          ) : null}

          <MatchJobDetailsCard job={lead.job} />

          {authToken ? (
            <TradieQuotePanel
              matchID={lead.id}
              token={authToken}
              jobStatus={lead.job.status}
              onQuoteSubmitted={() => {
                setLead((previous) =>
                  previous
                    ? {
                        ...previous,
                        status: "quoted",
                      }
                    : previous
                );
              }}
            />
          ) : null}
        </>
      ) : (
        !isLoading && (
          <EmptyStateCard
            title="Lead not found"
            description="This lead may have been removed or is no longer available for your profile."
            ctaLabel="Back to leads"
            ctaHref="/tradie/leads"
          />
        )
      )}
    </div>
  );
}
