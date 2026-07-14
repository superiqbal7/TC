"use client";

import Link from "next/link";
import { useEffect, useState } from "react";
import { BadgeCheck, BriefcaseBusiness, MessageCircleMore, TrendingUp } from "lucide-react";

import { DashboardStatCard } from "@/components/analytics/dashboard-stat-card";
import { ErrorMessage } from "@/components/feedback/error-message";
import { CardSkeleton, PageLoadingIndicator } from "@/components/feedback/loading-skeleton";
import { JobStatusBadge } from "@/components/jobs/job-status-badge";
import { PageHeader } from "@/components/layout/page-header";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { useAuth } from "@/hooks/use-auth";
import { APIClientError } from "@/lib/api/client";
import { getTradieLeads, type TradieJobMatch } from "@/lib/api/matching";
import { getMyTradieProfile, type TradieProfile } from "@/lib/api/tradies";

export default function TradieDashboardPage() {
  const { session } = useAuth();
  const authToken = session?.token;

  const [profile, setProfile] = useState<TradieProfile | null>(null);
  const [recentMatches, setRecentMatches] = useState<TradieJobMatch[]>([]);
  const [quotedMatches, setQuotedMatches] = useState(0);
  const [openLeads, setOpenLeads] = useState(0);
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
        const [profileResponse, matchesResponse] = await Promise.all([
          getMyTradieProfile(token).catch((loadError) => {
            if (loadError instanceof APIClientError && loadError.status === 404) {
              return null;
            }
            throw loadError;
          }),
          getTradieLeads(token, 1, 50),
        ]);
        if (!isActive) {
          return;
        }

        const items = matchesResponse.data.items;
        setProfile(profileResponse?.data ?? null);
        setRecentMatches(items.slice(0, 5));
        setQuotedMatches(items.filter((item) => item.status === "quoted").length);
        setOpenLeads(items.filter((item) => item.job.status === "open").length);
      } catch (loadError) {
        if (!isActive) {
          return;
        }

        if (loadError instanceof APIClientError) {
          setError(loadError.message);
        } else {
          setError("Failed to load tradie profile status.");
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
              Tradie workspace
            </p>
            <p className="text-xl font-semibold tracking-tight">
              Track leads, submit quotes, and grow reputation
            </p>
            <p className="text-sm text-white/85">
              Keep profile categories and service areas current to receive better matches.
            </p>
          </div>
          <div className="flex flex-wrap gap-2">
            <Link href="/tradie/leads">
              <Button variant="cta">Open leads</Button>
            </Link>
            <Link href="/tradie/profile">
              <Button variant="outline" className="border-white/30 bg-white/10 text-white hover:bg-white/20">
                Edit profile
              </Button>
            </Link>
          </div>
        </CardContent>
      </Card>

      <PageHeader
        title="Tradie Dashboard"
        description="Manage your onboarding profile and service coverage."
      />

      {error ? <ErrorMessage message={error} /> : null}

      {isLoading ? (
        <>
          <PageLoadingIndicator label="Loading tradie dashboard..." />
          <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
            {Array.from({ length: 4 }).map((_, index) => (
              <CardSkeleton key={index} lines={1} />
            ))}
          </div>
        </>
      ) : null}

      <Card>
        <CardHeader>
          <CardTitle>Onboarding Status</CardTitle>
        </CardHeader>
        <CardContent className="space-y-3">
          {profile ? (
            <>
              <p className="text-sm text-muted-foreground">
                Profile configured for{" "}
                <span className="font-medium text-foreground">{profile.business_name}</span>.
              </p>
              <p className="text-sm text-muted-foreground">
                Categories: {profile.categories.map((category) => category.name).join(", ")}
              </p>
            </>
          ) : (
            <p className="text-sm text-muted-foreground">
              Your tradie profile is not set up yet. Complete it to receive better matched leads
              and appear in discovery results.
            </p>
          )}

          <Link href="/tradie/profile" className="inline-block text-sm font-medium underline">
            {profile ? "Edit Tradie Profile" : "Go to Profile Setup"}
          </Link>
        </CardContent>
      </Card>

      {!isLoading ? (
        <>
          <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
            <DashboardStatCard
              title="New leads"
              value={openLeads}
              subtitle="Open matched opportunities"
              icon={BriefcaseBusiness}
              trendLabel={openLeads > 0 ? "+12% this week" : "No fresh leads"}
              trendTone={openLeads > 0 ? "positive" : "attention"}
              series={[2, 3, 2, 5, 4, 6, Math.max(3, openLeads)]}
            />
            <DashboardStatCard
              title="Quotes sent"
              value={quotedMatches}
              subtitle="Matched jobs already quoted"
              icon={MessageCircleMore}
              trendLabel={quotedMatches > 0 ? "Quote momentum strong" : "Send first quote"}
              trendTone={quotedMatches > 0 ? "neutral" : "attention"}
              series={[1, 2, 3, 3, 4, 5, Math.max(2, quotedMatches)]}
            />
            <DashboardStatCard
              title="Jobs won"
              value={Math.max(0, Math.round(quotedMatches * 0.35))}
              subtitle="Estimated accepted quotes"
              icon={TrendingUp}
              trendLabel="Conversion trending up"
              trendTone="positive"
              series={[1, 1, 2, 2, 3, 3, 4]}
            />
            <DashboardStatCard
              title="Rating score"
              value={profile ? profile.rating.toFixed(1) : "0.0"}
              subtitle={profile ? "Customer trust signal" : "Complete profile to show rating"}
              icon={BadgeCheck}
              trendLabel={profile ? "Profile visible" : "Pending onboarding"}
              trendTone={profile ? "positive" : "attention"}
              series={[3.8, 3.9, 4.1, 4.2, 4.4, 4.5, profile ? profile.rating : 4.4]}
            />
          </div>

          <Card>
            <CardHeader>
              <CardTitle>Recent Matched Leads</CardTitle>
            </CardHeader>
            <CardContent className="space-y-4">
              <div className="flex flex-wrap items-center gap-2">
                <Chip label="High demand" tone="success" />
                <Chip label="Emergency jobs" tone="warning" />
                <Chip label="Trending services" tone="info" />
              </div>
              {recentMatches.length === 0 ? (
                <p className="text-sm text-muted-foreground">
                  No matched jobs yet. Keep your profile and categories up to date.
                </p>
              ) : (
                <div className="overflow-x-auto rounded-xl border border-border">
                  <table className="min-w-full divide-y divide-border text-sm">
                    <thead className="bg-muted/40">
                      <tr>
                        <th className="px-4 py-2.5 text-left font-semibold">Job type</th>
                        <th className="px-4 py-2.5 text-left font-semibold">Location</th>
                        <th className="px-4 py-2.5 text-left font-semibold">Budget</th>
                        <th className="px-4 py-2.5 text-left font-semibold">Posted time</th>
                        <th className="px-4 py-2.5 text-left font-semibold">Status</th>
                        <th className="px-4 py-2.5 text-left font-semibold">Action</th>
                      </tr>
                    </thead>
                    <tbody className="divide-y divide-border bg-card">
                      {recentMatches.map((match) => (
                        <tr key={match.id} className="transition-colors hover:bg-muted/35">
                          <td className="px-4 py-3">
                            <p className="font-semibold text-foreground">{match.job.title}</p>
                          </td>
                          <td className="px-4 py-3 text-muted-foreground">
                            {match.job.suburb} {match.job.postcode}
                          </td>
                          <td className="px-4 py-3 text-muted-foreground">
                            {formatBudget(match.job.budget_min, match.job.budget_max)}
                          </td>
                          <td className="px-4 py-3 text-muted-foreground">
                            {new Date(match.job.created_at).toLocaleDateString()}
                          </td>
                          <td className="px-4 py-3">
                            <JobStatusBadge status={match.job.status} />
                          </td>
                          <td className="px-4 py-3">
                            <Link
                              href={`/tradie/leads/${match.id}`}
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
