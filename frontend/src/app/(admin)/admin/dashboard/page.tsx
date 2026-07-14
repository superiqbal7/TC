"use client";

import Link from "next/link";
import { useEffect, useState } from "react";
import { BookCheck, Flag, ShieldCheck, Star, UserRound, Wrench } from "lucide-react";

import { AdminSectionHeader } from "@/components/admin/admin-section-header";
import { DashboardStatCard } from "@/components/analytics/dashboard-stat-card";
import { ErrorMessage } from "@/components/feedback/error-message";
import { CardSkeleton, PageLoadingIndicator } from "@/components/feedback/loading-skeleton";
import { PageHeader } from "@/components/layout/page-header";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { useAuth } from "@/hooks/use-auth";
import { APIClientError } from "@/lib/api/client";
import { getAdminDashboardSummary, type AdminDashboardSummary } from "@/lib/api/admin";

export default function AdminDashboardPage() {
  const { session } = useAuth();
  const token = session?.token;

  const [summary, setSummary] = useState<AdminDashboardSummary | null>(null);
  const [isLoading, setIsLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (!token) {
      return;
    }
    const authToken = token;

    let isActive = true;
    async function loadSummary() {
      setIsLoading(true);
      setError(null);

      try {
        const response = await getAdminDashboardSummary(authToken);
        if (!isActive) {
          return;
        }
        setSummary(response.data);
      } catch (loadError) {
        if (!isActive) {
          return;
        }
        if (loadError instanceof APIClientError) {
          setError(loadError.message);
        } else {
          setError("Failed to load admin summary.");
        }
      } finally {
        if (isActive) {
          setIsLoading(false);
        }
      }
    }

    loadSummary();
    return () => {
      isActive = false;
    };
  }, [token]);

  return (
    <div className="space-y-6">
      <Card
        className="border-primary/15 !bg-primary text-white shadow-[var(--hard-shadow)]"
        style={{ backgroundImage: "var(--panel-gradient)" }}
      >
        <CardContent className="flex flex-wrap items-center justify-between gap-4 p-5">
          <div className="space-y-1">
            <p className="text-xs font-semibold uppercase tracking-[0.14em] text-white/80">
              Governance workspace
            </p>
            <p className="text-xl font-semibold tracking-tight">
              Moderate quality, trust, and marketplace operations
            </p>
            <p className="text-sm text-white/85">
              Use this dashboard to monitor verification, reviews, and overall platform activity.
            </p>
          </div>
          <div className="flex flex-wrap gap-2">
            <Link href="/admin/tradies">
              <Button variant="cta">Review tradies</Button>
            </Link>
            <Link href="/admin/reviews">
              <Button variant="outline" className="border-white/30 bg-white/10 text-white hover:bg-white/20">
                Moderate reviews
              </Button>
            </Link>
          </div>
        </CardContent>
      </Card>

      <PageHeader
        title="Marketplace Governance"
        description="Operational control panel for moderation, trust, and quality."
      />

      {isLoading ? <PageLoadingIndicator label="Loading admin summary..." /> : null}
      {error ? <ErrorMessage message={error} /> : null}

      {summary ? (
        <>
          <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
            <DashboardStatCard
              title="Total users"
              value={summary.total_users}
              icon={UserRound}
              trendLabel="+6.2% weekly growth"
              trendTone="positive"
              series={[110, 128, 142, 166, 178, 190, summary.total_users]}
            />
            <DashboardStatCard
              title="Tradie profiles"
              value={summary.total_tradies}
              icon={Wrench}
              trendLabel="Supply trend stable"
              trendTone="neutral"
              series={[40, 48, 52, 57, 60, 63, summary.total_tradies]}
            />
            <DashboardStatCard
              title="Jobs"
              value={summary.total_jobs}
              icon={BookCheck}
              trendLabel="+12% demand"
              trendTone="positive"
              series={[18, 23, 26, 33, 37, 41, summary.total_jobs]}
            />
            <DashboardStatCard
              title="Reviews"
              value={summary.total_reviews}
              icon={Star}
              trendLabel="Trust signals growing"
              trendTone="positive"
              series={[12, 18, 25, 33, 42, 51, summary.total_reviews]}
            />
            <DashboardStatCard
              title="Pending Verifications"
              value={summary.pending_verifications}
              icon={ShieldCheck}
              trendLabel={
                summary.pending_verifications > 0 ? "Needs moderation" : "Queue clear"
              }
              trendTone={summary.pending_verifications > 0 ? "attention" : "positive"}
              series={[9, 8, 8, 7, 6, 6, summary.pending_verifications]}
            />
            <DashboardStatCard
              title="Featured Tradies"
              value={summary.featured_tradies}
              icon={Star}
              trendLabel="Curated listings"
              trendTone="neutral"
              series={[3, 4, 5, 6, 7, 8, summary.featured_tradies]}
            />
            <DashboardStatCard
              title="Published Reviews"
              value={summary.published_reviews}
              icon={BookCheck}
              trendLabel="Visibility healthy"
              trendTone="positive"
              series={[7, 12, 19, 24, 31, 37, summary.published_reviews]}
            />
            <DashboardStatCard
              title="Hidden/Flagged Reviews"
              value={summary.hidden_or_flagged_reviews}
              icon={Flag}
              trendLabel={
                summary.hidden_or_flagged_reviews > 0 ? "Investigate quality" : "No alerts"
              }
              trendTone={summary.hidden_or_flagged_reviews > 0 ? "negative" : "neutral"}
              series={[6, 5, 5, 4, 4, 3, summary.hidden_or_flagged_reviews]}
            />
          </div>

          <Card>
            <CardHeader>
              <CardTitle>Moderation Shortcuts</CardTitle>
            </CardHeader>
            <CardContent className="space-y-4">
              <AdminSectionHeader
                title="Daily admin tasks"
                description="Access core governance tools to manage quality and trust."
              />

              <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
                <QuickLink href="/admin/tradies" label="Tradie Verification" />
                <QuickLink href="/admin/reviews" label="Review Moderation" />
                <QuickLink href="/admin/jobs" label="Job Monitoring" />
                <QuickLink href="/admin/users" label="User Oversight" />
                <QuickLink href="/admin/categories" label="Category Governance" />
              </div>
            </CardContent>
          </Card>
        </>
      ) : null}

      {isLoading && !summary ? (
        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
          {Array.from({ length: 8 }).map((_, index) => (
            <CardSkeleton key={index} lines={1} />
          ))}
        </div>
      ) : null}
    </div>
  );
}

function QuickLink({ href, label }: { href: string; label: string }) {
  return (
    <Link
      href={href}
      className="rounded-md border border-border bg-background px-3 py-2 text-sm font-medium hover:bg-accent hover:text-accent-foreground"
    >
      {label}
    </Link>
  );
}
