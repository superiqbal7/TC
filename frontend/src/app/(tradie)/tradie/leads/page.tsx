"use client";

import { useCallback, useEffect, useState } from "react";
import Link from "next/link";

import { EmptyStateCard } from "@/components/feedback/empty-state-card";
import { ErrorMessage } from "@/components/feedback/error-message";
import { CardSkeleton, PageLoadingIndicator } from "@/components/feedback/loading-skeleton";
import { LeadPriorityBadge } from "@/components/leads/lead-priority-badge";
import { LeadSummaryCard } from "@/components/leads/lead-summary-card";
import { JobStatusBadge } from "@/components/jobs/job-status-badge";
import { PageHeader } from "@/components/layout/page-header";
import { useAuth } from "@/hooks/use-auth";
import { APIClientError } from "@/lib/api/client";
import { getTradieLeads, type TradieJobMatch } from "@/lib/api/matching";
import { useFeatureFlag } from "@/lib/feature-flags";

export default function TradieLeadsPage() {
  const { session } = useAuth();
  const authToken = session?.token;
  const smartLeadMatchingEnabled = useFeatureFlag("smart_lead_matching", false);

  const [leads, setLeads] = useState<TradieJobMatch[]>([]);
  const [isLoading, setIsLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const loadLeads = useCallback(async () => {
    if (!authToken) {
      return;
    }
    setIsLoading(true);
    setError(null);

    try {
      const response = await getTradieLeads(authToken, 1, 50);
      setLeads(response.data.items);
    } catch (loadError) {
      if (loadError instanceof APIClientError) {
        setError(loadError.message);
      } else {
        setError("Failed to load tradie leads.");
      }
    } finally {
      setIsLoading(false);
    }
  }, [authToken]);

  useEffect(() => {
    loadLeads();
  }, [loadLeads]);

  return (
    <div className="space-y-6">
      <PageHeader
        title="Leads"
        description="Prioritize matched jobs using lead score, fit reasons, and job urgency."
      />

      {error ? <ErrorMessage message={error} onRetry={loadLeads} /> : null}
      {isLoading ? <PageLoadingIndicator label="Loading leads..." /> : null}

      {!isLoading && leads.length === 0 ? (
        <EmptyStateCard
          title="No leads yet"
          description="As customers post matching jobs in your areas and categories, leads will appear here."
          ctaLabel="Complete tradie profile"
          ctaHref="/tradie/profile"
        />
      ) : null}

      {isLoading ? (
        <div className="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
          {Array.from({ length: 6 }).map((_, index) => (
            <CardSkeleton key={index} lines={2} />
          ))}
        </div>
      ) : null}

      {!isLoading && leads.length > 0 ? (
        <>
          {smartLeadMatchingEnabled ? (
            <div className="overflow-x-auto rounded-xl border border-border">
              <table className="min-w-full divide-y divide-border text-sm">
                <thead className="bg-muted/40">
                  <tr>
                    <th className="px-4 py-2.5 text-left font-semibold">Job</th>
                    <th className="px-4 py-2.5 text-left font-semibold">Location</th>
                    <th className="px-4 py-2.5 text-left font-semibold">Budget</th>
                    <th className="px-4 py-2.5 text-left font-semibold">Lead score</th>
                    <th className="px-4 py-2.5 text-left font-semibold">Priority</th>
                    <th className="px-4 py-2.5 text-left font-semibold">Status</th>
                    <th className="px-4 py-2.5 text-left font-semibold">Action</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-border bg-card">
                  {leads.map((lead) => (
                    <tr key={lead.id} className="transition-colors hover:bg-muted/35">
                      <td className="px-4 py-3">
                        <p className="font-semibold text-foreground">{lead.job.title}</p>
                        <p className="line-clamp-1 text-xs text-muted-foreground">
                          {lead.lead_reason || lead.match_reason}
                        </p>
                      </td>
                      <td className="px-4 py-3 text-muted-foreground">
                        {lead.job.suburb} {lead.job.postcode}
                      </td>
                      <td className="px-4 py-3 text-muted-foreground">
                        {formatBudget(lead.job.budget_min, lead.job.budget_max)}
                      </td>
                      <td className="px-4 py-3 font-semibold text-foreground">{lead.lead_score}%</td>
                      <td className="px-4 py-3">
                        <LeadPriorityBadge score={lead.lead_score} />
                      </td>
                      <td className="px-4 py-3">
                        <JobStatusBadge status={lead.job.status} />
                      </td>
                      <td className="px-4 py-3">
                        <Link
                          href={`/tradie/leads/${lead.id}`}
                          className="inline-flex rounded-lg border border-border px-2.5 py-1.5 text-xs font-semibold text-foreground transition-colors hover:bg-secondary"
                        >
                          Open lead
                        </Link>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          ) : (
            <div className="grid gap-4 md:grid-cols-2">
              {leads.map((lead) => (
                <LeadSummaryCard key={lead.id} lead={lead} />
              ))}
            </div>
          )}
        </>
      ) : null}
    </div>
  );
}

function formatBudget(min?: number | null, max?: number | null) {
  if (!min && !max) {
    return "Budget open";
  }
  if (min && max) {
    return `$${Number(min).toLocaleString()} - $${Number(max).toLocaleString()}`;
  }
  const amount = min ?? max ?? 0;
  return `$${Number(amount).toLocaleString()}`;
}
