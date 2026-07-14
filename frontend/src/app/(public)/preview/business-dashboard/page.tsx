"use client";

import Link from "next/link";

import { PreviewShell } from "@/components/marketing/preview-shell";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { useFeatureFlag } from "@/lib/feature-flags";

const teamPipeline = [
  { label: "Incoming leads", value: "74" },
  { label: "Quotes sent", value: "49" },
  { label: "Booked jobs", value: "26" },
  { label: "Repeat customers", value: "11" },
];

const performanceRows = [
  { member: "Alex", leads: 14, won: 6, rating: "4.9" },
  { member: "Mia", leads: 11, won: 4, rating: "4.7" },
  { member: "Noah", leads: 9, won: 3, rating: "4.8" },
];

export default function BusinessDashboardPreviewPage() {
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
              Business preview is hidden. Sign in with a tradie account to continue onboarding.
            </p>
          </CardContent>
        </Card>
      </PreviewShell>
    );
  }

  return (
    <PreviewShell
      badge="Preview Mode"
      title="Business Dashboard Preview"
      description="A read-only look at how multi-tradie businesses can monitor team performance and marketplace pipeline."
    >
      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        {teamPipeline.map((item) => (
          <Card key={item.label} className="border-primary/12 bg-card/95">
            <CardHeader className="pb-1">
              <CardTitle className="text-sm text-muted-foreground">{item.label}</CardTitle>
            </CardHeader>
            <CardContent>
              <p className="text-2xl font-semibold text-foreground">{item.value}</p>
            </CardContent>
          </Card>
        ))}
      </div>

      <div className="grid gap-4 lg:grid-cols-[1.15fr_1fr]">
        <Card>
          <CardHeader>
            <CardTitle>Team performance snapshot</CardTitle>
          </CardHeader>
          <CardContent className="space-y-3">
            {performanceRows.map((row) => (
              <div
                key={row.member}
                className="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-border/80 bg-card p-3 text-sm"
              >
                <p className="font-medium text-foreground">{row.member}</p>
                <div className="flex flex-wrap gap-4 text-muted-foreground">
                  <span>Leads: {row.leads}</span>
                  <span>Won: {row.won}</span>
                  <span>Rating: {row.rating}</span>
                </div>
              </div>
            ))}
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle>Monthly highlights</CardTitle>
          </CardHeader>
          <CardContent className="space-y-3 text-sm">
            <Highlight text="Electrical and plumbing categories are driving the highest conversion this month." />
            <Highlight text="Average customer response time improved by 22% after lead qualification updates." />
            <Highlight text="Featured listings generated 2.1x more profile views in metro service areas." />
          </CardContent>
        </Card>
      </div>

      <Card className="border-primary/20 bg-primary/5">
        <CardContent className="flex flex-wrap items-center justify-between gap-3 p-4">
          <div>
            <p className="text-sm font-semibold text-foreground">Need team-level lead flow like this?</p>
            <p className="text-sm text-muted-foreground">
              Start with tradie onboarding and scale into business workflows as your pipeline grows.
            </p>
          </div>
          <div className="flex flex-wrap gap-2">
            <Link href="/join-tradie">
              <Button variant="cta">Join as tradie</Button>
            </Link>
            <Link href="/for-tradies">
              <Button variant="outline">Back to tradie page</Button>
            </Link>
          </div>
        </CardContent>
      </Card>
    </PreviewShell>
  );
}

function Highlight({ text }: { text: string }) {
  return (
    <div className="rounded-xl border border-border/70 bg-card p-3">
      <p className="text-muted-foreground">{text}</p>
    </div>
  );
}
