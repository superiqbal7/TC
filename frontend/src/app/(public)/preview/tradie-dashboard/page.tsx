"use client";

import Link from "next/link";

import { PreviewShell } from "@/components/marketing/preview-shell";
import { MatchScoreBadge } from "@/components/jobs/match-score-badge";
import { QuoteStatusBadge } from "@/components/quotes/quote-status-badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { useFeatureFlag } from "@/lib/feature-flags";

const sampleLeads = [
  {
    job: "Replace hot water system",
    area: "Parramatta 2150",
    matchScore: 92,
  },
  {
    job: "Install downlights in living room",
    area: "Ryde 2112",
    matchScore: 87,
  },
  {
    job: "Bathroom leak repair",
    area: "Sydney 2000",
    matchScore: 95,
  },
];

const sampleQuoteStatuses = [
  { job: "Hot water replacement", status: "submitted" as const },
  { job: "Switchboard safety check", status: "accepted" as const },
  { job: "Outdoor light wiring", status: "rejected" as const },
];

export default function TradieDashboardPreviewPage() {
  const demoDashboardsEnabled = useFeatureFlag("demo_dashboards", true);

  if (!demoDashboardsEnabled) {
    return (
      <PreviewShell
        badge="Unavailable"
        title="Preview mode is disabled"
        description="Admin has turned off demo dashboards for now."
      >
        <Card>
          <CardContent className="pt-6">
            <p className="text-sm text-muted-foreground">
              You can still join as a tradie and access live dashboard data after authentication.
            </p>
          </CardContent>
        </Card>
      </PreviewShell>
    );
  }

  return (
    <PreviewShell
      badge="Preview Mode"
      title="Tradie Dashboard Preview"
      description="This read-only view shows how tradies manage matched leads, send quotes, and track outcomes."
    >
      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <StatCard title="New matched leads" value="8" />
        <StatCard title="Quotes this week" value="14" />
        <StatCard title="Accepted quotes" value="5" />
        <StatCard title="Average rating" value="4.8" />
      </div>

      <div className="grid gap-4 lg:grid-cols-[1.2fr_1fr]">
        <Card>
          <CardHeader>
            <CardTitle>Lead inbox preview</CardTitle>
          </CardHeader>
          <CardContent className="space-y-3">
            {sampleLeads.map((lead) => (
              <div
                key={lead.job}
                className="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-border/80 bg-card p-3"
              >
                <div>
                  <p className="font-medium text-foreground">{lead.job}</p>
                  <p className="text-xs text-muted-foreground">{lead.area}</p>
                </div>
                <MatchScoreBadge score={lead.matchScore} />
              </div>
            ))}
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle>Quote pipeline</CardTitle>
          </CardHeader>
          <CardContent className="space-y-3">
            {sampleQuoteStatuses.map((quote) => (
              <div key={quote.job} className="rounded-xl border border-border/80 bg-card p-3">
                <p className="font-medium text-foreground">{quote.job}</p>
                <div className="mt-2">
                  <QuoteStatusBadge status={quote.status} />
                </div>
              </div>
            ))}
          </CardContent>
        </Card>
      </div>

      <Card className="border-primary/20 bg-primary/5">
        <CardContent className="flex flex-wrap items-center justify-between gap-3 p-4">
          <div>
            <p className="text-sm font-semibold text-foreground">Join now and start receiving leads</p>
            <p className="text-sm text-muted-foreground">
              Complete the guided onboarding to appear in customer discovery and matching.
            </p>
          </div>
          <Link href="/join-tradie">
            <Button variant="cta">Start tradie onboarding</Button>
          </Link>
        </CardContent>
      </Card>
    </PreviewShell>
  );
}

function StatCard({ title, value }: { title: string; value: string }) {
  return (
    <Card className="border-primary/12 bg-card/95">
      <CardHeader className="pb-1">
        <CardTitle className="text-sm text-muted-foreground">{title}</CardTitle>
      </CardHeader>
      <CardContent>
        <p className="text-2xl font-semibold text-foreground">{value}</p>
      </CardContent>
    </Card>
  );
}
