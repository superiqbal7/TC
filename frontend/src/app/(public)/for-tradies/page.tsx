"use client";

import Link from "next/link";
import { useEffect, useState } from "react";

import { LocationAutocompleteInput } from "@/components/forms/location-autocomplete-input";
import { DemoDashboardCard } from "@/components/marketing/demo-dashboard-card";
import { PageContainer } from "@/components/layout/page-container";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { getCategories, type Category } from "@/lib/api/categories";
import { APIClientError } from "@/lib/api/client";
import { useFeatureFlag } from "@/lib/feature-flags";
import type { LocationSuggestion } from "@/lib/location";

const valueProps = [
  {
    title: "Higher quality leads",
    detail:
      "Structured jobs reduce noise so you spend less time on leads that never convert.",
  },
  {
    title: "Fewer competitors per lead",
    detail: "Matching is category and service-area based so jobs are more relevant.",
  },
  {
    title: "Reputation growth",
    detail: "Verified status and customer reviews increase trust and repeat work.",
  },
];

const demandPreview = [
  { category: "Plumbing", area: "Sydney 2000", urgency: "Urgent", budget: "$250 - $500" },
  {
    category: "Electrical",
    area: "Parramatta 2150",
    urgency: "Within week",
    budget: "$400 - $900",
  },
  { category: "Cleaning", area: "Chatswood 2067", urgency: "Flexible", budget: "$180 - $350" },
];

export default function ForTradiesPage() {
  const guestTradieOnboardingEnabled = useFeatureFlag("guest_tradie_onboarding", true);
  const demoDashboardsEnabled = useFeatureFlag("demo_dashboards", true);
  const joinTradieHref = guestTradieOnboardingEnabled ? "/join-tradie" : "/auth/register";

  const [categories, setCategories] = useState<Category[]>([]);
  const [locationQuery, setLocationQuery] = useState("");
  const [selectedLocation, setSelectedLocation] = useState<LocationSuggestion | null>(null);

  useEffect(() => {
    let isActive = true;
    async function loadCategories() {
      try {
        const response = await getCategories(1, 12);
        if (!isActive) {
          return;
        }
        setCategories(response.data.items.slice(0, 8));
      } catch (error) {
        if (!isActive) {
          return;
        }
        if (error instanceof APIClientError) {
          setCategories([]);
          return;
        }
        setCategories([]);
      }
    }

    loadCategories();
    return () => {
      isActive = false;
    };
  }, []);

  return (
    <PageContainer className="space-y-10 pb-14">
      <section
        className="rounded-3xl border border-border/70 bg-primary px-6 py-10 text-white shadow-[var(--hard-shadow)] sm:px-10"
        style={{ backgroundImage: "var(--panel-gradient)" }}
      >
        <div className="grid gap-6 md:grid-cols-[1.25fr_0.9fr] md:items-center">
          <div className="space-y-4">
            <p className="text-xs font-semibold uppercase tracking-[0.14em] text-white/80">
              For Tradies & Service Businesses
            </p>
            <h1 className="text-3xl font-semibold tracking-tight sm:text-4xl">
              Turn qualified local demand into booked jobs.
            </h1>
            <p className="max-w-xl text-sm text-white/90 sm:text-base">
              Join TradieConnect with a guided setup. Share your service area and category, then
              receive relevant leads and quote from one clean dashboard.
            </p>
            <div className="flex flex-wrap gap-3">
              <Link href={joinTradieHref}>
                <Button variant="cta" size="lg">
                  {guestTradieOnboardingEnabled ? "Join as tradie" : "Create tradie account"}
                </Button>
              </Link>
              {demoDashboardsEnabled ? (
                <Link href="/preview/tradie-dashboard">
                  <Button
                    variant="outline"
                    size="lg"
                    className="border-white/35 bg-white/10 text-white hover:bg-white/20"
                  >
                    Preview tradie dashboard
                  </Button>
                </Link>
              ) : null}
            </div>
          </div>

            <Card className="border-white/20 bg-white/10 text-white">
              <CardHeader>
                <CardTitle className="text-lg">Live demand snapshot</CardTitle>
              </CardHeader>
            <CardContent className="space-y-3 text-sm">
              <div className="space-y-2">
                <label
                  htmlFor="tradie-demand-location"
                  className="text-sm font-semibold text-white/95"
                >
                  Check demand near your area
                </label>
                <p className="text-xs text-white/85">Type suburb or postcode</p>
                <LocationAutocompleteInput
                  id="tradie-demand-location"
                  value={locationQuery}
                  onChange={setLocationQuery}
                  onSelect={(location) => setSelectedLocation(location)}
                  placeholder="e.g. Parramatta or 2150"
                />
              </div>
              {selectedLocation ? (
                <p className="rounded-lg border border-white/25 bg-white/10 px-3 py-2 text-xs text-white/90">
                  Showing sample demand near {selectedLocation.suburb}, {selectedLocation.state}{" "}
                  {selectedLocation.postcode}
                </p>
              ) : null}
              {demandPreview.map((item) => (
                <div
                  key={`${item.category}-${item.area}`}
                  className="rounded-xl border border-white/20 bg-white/10 p-3"
                >
                  <p className="font-medium">{item.category}</p>
                  <p className="text-white/85">
                    {selectedLocation
                      ? `${selectedLocation.suburb} ${selectedLocation.postcode}`
                      : item.area}
                  </p>
                  <p className="text-white/80">
                    {item.urgency} • {item.budget}
                  </p>
                </div>
              ))}
            </CardContent>
          </Card>
        </div>
      </section>

      <section className="grid gap-4 md:grid-cols-3">
        {valueProps.map((item) => (
          <Card key={item.title} className="border-primary/12 bg-card/95">
            <CardHeader>
              <CardTitle className="text-lg">{item.title}</CardTitle>
            </CardHeader>
            <CardContent>
              <p className="text-sm text-muted-foreground">{item.detail}</p>
            </CardContent>
          </Card>
        ))}
      </section>

      <section className="space-y-4">
        <div>
          <p className="text-xs font-semibold uppercase tracking-[0.14em] text-primary">
            How joining works
          </p>
          <h2 className="text-2xl font-semibold tracking-tight sm:text-3xl">
            A simple onboarding flow for busy tradies
          </h2>
        </div>

        <div className="grid gap-4 lg:grid-cols-3">
          <StepCard
            number="1"
            title="Tell us your main trade"
            detail="Share your category, location, and contact details in plain language."
          />
          <StepCard
            number="2"
            title="Set your service area"
            detail="Define where you work so leads are relevant and practical."
          />
          <StepCard
            number="3"
            title="Start receiving leads"
            detail="Open matched jobs, send quotes, and build your rating profile."
          />
        </div>
      </section>

      <section className="space-y-4">
        <div>
          <p className="text-xs font-semibold uppercase tracking-[0.14em] text-primary">
            Supported categories
          </p>
          <h2 className="text-2xl font-semibold tracking-tight sm:text-3xl">
            Built for practical trade work
          </h2>
        </div>
        <div className="flex flex-wrap gap-2">
          {categories.length > 0 ? (
            categories.map((category) => (
              <span
                key={category.id}
                className="rounded-full border border-border/80 bg-card/95 px-3 py-1.5 text-sm text-foreground"
              >
                {category.name}
              </span>
            ))
          ) : (
            <p className="text-sm text-muted-foreground">
              Category highlights are loading. You can still continue onboarding.
            </p>
          )}
        </div>
      </section>

      {demoDashboardsEnabled ? (
        <DemoDashboardCard
          title="Tradie dashboard preview"
          description="See matched leads, quote pipeline, and performance cards before signing up."
          href="/preview/tradie-dashboard"
          stats={[
            { label: "Active leads", value: "8" },
            { label: "Quotes this week", value: "14" },
            { label: "Accepted quotes", value: "5" },
            { label: "Average rating", value: "4.8" },
          ]}
        />
      ) : null}
    </PageContainer>
  );
}

function StepCard({
  number,
  title,
  detail,
}: {
  number: string;
  title: string;
  detail: string;
}) {
  return (
    <Card className="h-full">
      <CardHeader className="space-y-2">
        <p className="inline-flex size-8 items-center justify-center rounded-full bg-secondary text-sm font-semibold text-secondary-foreground">
          {number}
        </p>
        <CardTitle className="text-lg">{title}</CardTitle>
      </CardHeader>
      <CardContent>
        <p className="text-sm text-muted-foreground">{detail}</p>
      </CardContent>
    </Card>
  );
}
