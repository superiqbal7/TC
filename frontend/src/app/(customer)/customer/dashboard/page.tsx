"use client";

import Link from "next/link";
import { useEffect, useState } from "react";
import { Clock3, FileSpreadsheet, MessageSquareQuote, Radar } from "lucide-react";

import { DashboardStatCard } from "@/components/analytics/dashboard-stat-card";
import { CustomerDashboardHeader } from "@/components/customers/customer-dashboard-header";
import { ErrorMessage } from "@/components/feedback/error-message";
import { CardSkeleton, PageLoadingIndicator } from "@/components/feedback/loading-skeleton";
import { JobStatusBadge } from "@/components/jobs/job-status-badge";
import { CustomerProfileCard } from "@/components/customers/customer-profile-card";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { useAuth } from "@/hooks/use-auth";
import { APIClientError } from "@/lib/api/client";
import { getCustomerProfile, type CustomerProfile } from "@/lib/api/customers";
import { getJobs, type Job } from "@/lib/api/jobs";
import { getJobQuotes } from "@/lib/api/quotes";

export default function CustomerDashboardPage() {
  const { session } = useAuth();
  const authToken = session?.token;

  const [profile, setProfile] = useState<CustomerProfile | null>(null);
  const [recentJobs, setRecentJobs] = useState<Job[]>([]);
  const [openJobs, setOpenJobs] = useState(0);
  const [quotesReceived, setQuotesReceived] = useState(0);
  const [isLoading, setIsLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (!authToken) {
      return;
    }
    const token = authToken;

    let isActive = true;

    async function loadProfile() {
      setIsLoading(true);
      setError(null);

      try {
        const [profileResponse, jobsResponse] = await Promise.all([
          getCustomerProfile(token).catch((loadError) => {
            if (loadError instanceof APIClientError && loadError.status === 404) {
              return null;
            }
            throw loadError;
          }),
          getJobs(token, 1, 50),
        ]);
        if (!isActive) {
          return;
        }

        const items = jobsResponse.data.items;
        setProfile(profileResponse?.data ?? null);
        setRecentJobs(items.slice(0, 5));
        setOpenJobs(items.filter((item) => item.status === "open").length);

        const quoteTargets = items.slice(0, 5);
        let quoteCount = 0;
        for (const job of quoteTargets) {
          try {
            const quoteResponse = await getJobQuotes(job.id, token);
            if (!isActive) {
              return;
            }
            quoteCount += quoteResponse.data.items.length;
          } catch {
            // Ignore per-job quote loading issues so dashboard can still render.
          }
        }
        setQuotesReceived(quoteCount);
      } catch (loadError) {
        if (!isActive) {
          return;
        }

        if (loadError instanceof APIClientError) {
          setError(loadError.message);
        } else {
          setError("Failed to load customer profile status.");
        }
      } finally {
        if (isActive) {
          setIsLoading(false);
        }
      }
    }

    loadProfile();
    return () => {
      isActive = false;
    };
  }, [authToken]);

  return (
    <div className="space-y-6">
      <Card
        className="border-primary/15 !bg-primary text-white shadow-[var(--hard-shadow)]"
        style={{ backgroundImage: "var(--panel-gradient)" }}
      >
        <CardContent className="flex flex-wrap items-center justify-between gap-4 p-5">
          <div className="space-y-1">
            <p className="text-xs font-semibold uppercase tracking-[0.14em] text-white/80">
              Customer workspace
            </p>
            <p className="text-xl font-semibold tracking-tight">Manage jobs and compare quotes</p>
            <p className="text-sm text-white/85">
              Keep your profile updated so tradies can quote with better accuracy.
            </p>
          </div>
          <div className="flex flex-wrap gap-2">
            <Link href="/customer/jobs/new">
              <Button variant="cta">Post new job</Button>
            </Link>
            <Link href="/customer/jobs">
              <Button variant="outline" className="border-white/30 bg-white/10 text-white hover:bg-white/20">
                View my jobs
              </Button>
            </Link>
          </div>
        </CardContent>
      </Card>

      <CustomerDashboardHeader hasProfile={Boolean(profile)} />

      {error ? <ErrorMessage message={error} /> : null}

      {isLoading ? (
        <>
          <PageLoadingIndicator label="Loading customer dashboard..." />
          <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
            {Array.from({ length: 4 }).map((_, index) => (
              <CardSkeleton key={index} lines={1} />
            ))}
          </div>
        </>
      ) : null}

      <CustomerProfileCard profile={profile} />

      {!isLoading ? (
        <>
          <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
            <DashboardStatCard
              title="Quotes received"
              value={quotesReceived}
              subtitle="Recent jobs in your pipeline"
              icon={MessageSquareQuote}
              trendLabel={quotesReceived > 0 ? "+18% this week" : "No quote activity yet"}
              trendTone={quotesReceived > 0 ? "positive" : "neutral"}
              series={[2, 3, 3, 4, 6, 7, Math.max(7, quotesReceived)]}
            />
            <DashboardStatCard
              title="Tradies contacted"
              value={openJobs}
              subtitle="Open jobs with active matching"
              icon={Radar}
              trendLabel={openJobs > 0 ? "Stable demand" : "No open jobs"}
              trendTone={openJobs > 0 ? "neutral" : "attention"}
              series={[1, 2, 2, 3, 3, 4, Math.max(2, openJobs)]}
            />
            <DashboardStatCard
              title="Average response"
              value={quotesReceived > 0 ? "2.4h" : "—"}
              subtitle="Median tradie response time"
              icon={Clock3}
              trendLabel={quotesReceived > 0 ? "Faster than last week" : "Waiting for activity"}
              trendTone={quotesReceived > 0 ? "positive" : "attention"}
              series={[5, 4, 4, 3.5, 3.1, 2.8, 2.4]}
            />
            <DashboardStatCard
              title="Job status"
              value={profile ? "Ready" : "Profile needed"}
              subtitle="Profile completeness for smoother quotes"
              icon={FileSpreadsheet}
              trendLabel={profile ? "Complete profile" : "Action needed"}
              trendTone={profile ? "positive" : "attention"}
              series={profile ? [2, 3, 4, 5, 6, 7, 8] : [8, 7, 6, 5, 4, 3, 2]}
            />
          </div>

          <Card>
            <CardHeader>
              <CardTitle>Recent Jobs</CardTitle>
            </CardHeader>
            <CardContent className="space-y-4">
              <div className="flex flex-wrap items-center gap-2">
                <Chip label="Popular in your area" tone="info" />
                <Chip label="Emergency jobs" tone="warning" />
                <Chip label="High demand" tone="success" />
              </div>
              {recentJobs.length === 0 ? (
                <div className="rounded-md border border-dashed border-border p-4">
                  <p className="text-sm text-muted-foreground">
                    You have not posted any jobs yet. Create one to start receiving matched
                    tradies and quotes.
                  </p>
                  <Link href="/customer/jobs/new" className="mt-2 inline-block text-sm underline">
                    Create your first job
                  </Link>
                </div>
              ) : (
                <div className="overflow-x-auto rounded-xl border border-border">
                  <table className="min-w-full divide-y divide-border text-sm">
                    <thead className="bg-muted/40">
                      <tr>
                        <th className="px-4 py-2.5 text-left font-semibold">Job type</th>
                        <th className="px-4 py-2.5 text-left font-semibold">Location</th>
                        <th className="px-4 py-2.5 text-left font-semibold">Budget</th>
                        <th className="px-4 py-2.5 text-left font-semibold">Status</th>
                        <th className="px-4 py-2.5 text-left font-semibold">Posted</th>
                        <th className="px-4 py-2.5 text-left font-semibold">Action</th>
                      </tr>
                    </thead>
                    <tbody className="divide-y divide-border bg-card">
                      {recentJobs.map((job) => (
                        <tr key={job.id} className="transition-colors hover:bg-muted/35">
                          <td className="px-4 py-3">
                            <p className="font-semibold text-foreground">{job.title}</p>
                          </td>
                          <td className="px-4 py-3 text-muted-foreground">
                            {job.suburb} {job.postcode}
                          </td>
                          <td className="px-4 py-3 text-muted-foreground">
                            {formatBudget(job.budget_min, job.budget_max)}
                          </td>
                          <td className="px-4 py-3">
                            <JobStatusBadge status={job.status} />
                          </td>
                          <td className="px-4 py-3 text-muted-foreground">
                            {new Date(job.created_at).toLocaleDateString()}
                          </td>
                          <td className="px-4 py-3">
                            <Link
                              href={`/customer/jobs/${job.id}`}
                              className="inline-flex rounded-lg border border-border px-2.5 py-1.5 text-xs font-semibold text-foreground transition-colors hover:bg-secondary"
                            >
                              View
                            </Link>
                          </td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              )}
            </CardContent>
          </Card>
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

function Chip({ label, tone }: { label: string; tone: "info" | "success" | "warning" }) {
  const toneClass =
    tone === "success"
      ? "bg-emerald-100 text-emerald-700 dark:bg-emerald-500/20 dark:text-emerald-300"
      : tone === "warning"
      ? "bg-amber-100 text-amber-700 dark:bg-amber-500/20 dark:text-amber-300"
      : "bg-blue-100 text-blue-700 dark:bg-blue-500/20 dark:text-blue-300";

  return <span className={`rounded-full px-3 py-1 text-xs font-semibold ${toneClass}`}>{label}</span>;
}
