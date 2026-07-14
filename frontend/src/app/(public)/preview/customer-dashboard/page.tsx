"use client";

import Link from "next/link";

import { PreviewShell } from "@/components/marketing/preview-shell";
import { JobStatusBadge } from "@/components/jobs/job-status-badge";
import { QuoteStatusBadge } from "@/components/quotes/quote-status-badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { useFeatureFlag } from "@/lib/feature-flags";

const sampleJobs = [
  { id: "J-3021", title: "Fix leaking kitchen tap", suburb: "Parramatta", status: "open" as const },
  { id: "J-3018", title: "Install new ceiling lights", suburb: "Ryde", status: "completed" as const },
  { id: "J-3017", title: "Garden cleanup", suburb: "Chatswood", status: "cancelled" as const },
];

const sampleQuotes = [
  { tradie: "BluePipe Services", amount: "$320", status: "submitted" as const },
  { tradie: "NorthWest Plumbing", amount: "$290", status: "accepted" as const },
  { tradie: "QuickFix Group", amount: "$350", status: "rejected" as const },
];

export default function CustomerDashboardPreviewPage() {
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
              You can still explore the main marketplace and sign in for full functionality.
            </p>
          </CardContent>
        </Card>
      </PreviewShell>
    );
  }

  return (
    <PreviewShell
      badge="Preview Mode"
      title="Customer Dashboard Preview"
      description="This read-only example shows how customers track jobs, compare quotes, and take action quickly."
    >
      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <StatCard title="Open jobs" value="3" />
        <StatCard title="Quotes received" value="12" />
        <StatCard title="Accepted quotes" value="5" />
        <StatCard title="Avg response time" value="2.4h" />
      </div>

      <div className="grid gap-4 lg:grid-cols-[1.25fr_1fr]">
        <Card>
          <CardHeader>
            <CardTitle>Recent jobs</CardTitle>
          </CardHeader>
          <CardContent className="space-y-3">
            {sampleJobs.map((job) => (
              <div
                key={job.id}
                className="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-border/80 bg-card p-3"
              >
                <div>
                  <p className="font-medium text-foreground">{job.title}</p>
                  <p className="text-xs text-muted-foreground">
                    {job.id} • {job.suburb}
                  </p>
                </div>
                <JobStatusBadge status={job.status} />
              </div>
            ))}
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle>Quote comparison</CardTitle>
          </CardHeader>
          <CardContent className="space-y-3">
            {sampleQuotes.map((quote) => (
              <div key={quote.tradie} className="rounded-xl border border-border/80 bg-card p-3">
                <div className="flex items-center justify-between gap-2">
                  <p className="font-medium text-foreground">{quote.tradie}</p>
                  <QuoteStatusBadge status={quote.status} />
                </div>
                <p className="mt-1 text-sm text-muted-foreground">Quote amount</p>
                <p className="text-xl font-semibold text-foreground">{quote.amount}</p>
              </div>
            ))}
          </CardContent>
        </Card>
      </div>

      <Card className="border-primary/20 bg-primary/5">
        <CardContent className="flex flex-wrap items-center justify-between gap-3 p-4">
          <div>
            <p className="text-sm font-semibold text-foreground">Ready to post your first job?</p>
            <p className="text-sm text-muted-foreground">
              Start the guided flow and we will match relevant tradies for your location.
            </p>
          </div>
          <Link href="/start-job">
            <Button variant="cta">Start guided job wizard</Button>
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
