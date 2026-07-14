"use client";

import Link from "next/link";
import { useMemo, useState } from "react";

import { FormField } from "@/components/forms/form-field";
import { JobTypeAutocompleteInput } from "@/components/forms/job-type-autocomplete-input";
import { LocationAutocompleteInput } from "@/components/forms/location-autocomplete-input";
import { Button } from "@/components/ui/button";
import { Card, CardContent } from "@/components/ui/card";
import type { Category } from "@/lib/api/categories";
import { useFeatureFlag } from "@/lib/feature-flags";
import type { LocationSuggestion } from "@/lib/location";

interface HeroSectionProps {
  categories: Category[];
  categoriesCount: number;
  tradiesCount: number;
}

export function HeroSection({ categories, categoriesCount, tradiesCount }: HeroSectionProps) {
  const guestJobPostingEnabled = useFeatureFlag("guest_job_posting", true);
  const guestTradieOnboardingEnabled = useFeatureFlag("guest_tradie_onboarding", true);

  const [jobNeed, setJobNeed] = useState("");
  const [categoryHint, setCategoryHint] = useState<string | undefined>(undefined);
  const [locationQuery, setLocationQuery] = useState("");
  const [selectedLocation, setSelectedLocation] = useState<LocationSuggestion | null>(null);

  const startJobHref = useMemo(() => {
    if (!guestJobPostingEnabled) {
      return "/auth/login?next=/customer/jobs/new";
    }

    const query = new URLSearchParams();
    if (jobNeed.trim() !== "") {
      query.set("need", jobNeed.trim());
    }
    if (selectedLocation?.postcode) {
      query.set("postcode", selectedLocation.postcode);
    }
    if (selectedLocation?.suburb) {
      query.set("suburb", selectedLocation.suburb);
    }
    if (categoryHint) {
      query.set("category_hint", categoryHint);
    }
    const params = query.toString();
    return params ? `/start-job?${params}` : "/start-job";
  }, [categoryHint, guestJobPostingEnabled, jobNeed, selectedLocation]);

  const joinTradieHref = guestTradieOnboardingEnabled ? "/join-tradie" : "/auth/register";

  return (
    <section className="relative overflow-hidden rounded-3xl border border-border/80 px-6 py-10 shadow-[var(--hard-shadow)] sm:px-10 sm:py-14">
      <div className="absolute inset-0 -z-10" style={{ backgroundImage: "var(--hero-gradient)" }} />
      <div className="absolute -left-16 top-8 -z-10 h-56 w-56 rounded-full bg-cyan-300/45 blur-3xl dark:bg-cyan-500/30" />
      <div className="absolute left-[22%] top-0 -z-10 h-52 w-52 rounded-full bg-violet-300/42 blur-3xl dark:bg-violet-500/28" />
      <div className="absolute right-[14%] top-12 -z-10 h-64 w-64 rounded-full bg-fuchsia-300/35 blur-3xl dark:bg-fuchsia-500/25" />
      <div className="absolute -bottom-20 right-0 -z-10 h-72 w-72 rounded-full bg-amber-200/44 blur-3xl dark:bg-amber-400/18" />

      <div className="grid gap-8 lg:grid-cols-[1.2fr_0.95fr] lg:items-center">
        <div className="space-y-5">
          <p className="inline-flex rounded-full border border-white/70 bg-white/88 px-3 py-1 text-xs font-semibold uppercase tracking-[0.14em] text-primary shadow-sm dark:border-white/30 dark:bg-slate-900/70">
            Modern Guided Marketplace
          </p>
          <h1 className="max-w-2xl text-4xl font-bold leading-tight tracking-tight text-foreground sm:text-5xl lg:text-6xl">
            Find the right tradie{" "}
            <span className="bg-gradient-to-r from-blue-700 via-violet-600 to-fuchsia-600 bg-clip-text text-transparent dark:from-blue-300 dark:via-violet-300 dark:to-fuchsia-300">
              faster
            </span>{" "}
            with clearer quotes and less hassle.
          </h1>
          <p className="max-w-xl text-lg leading-relaxed text-foreground/85">
            Start your job request in minutes. We guide the details, match relevant tradies, and
            make quote comparison clear and simple.
          </p>

          <div className="flex flex-wrap gap-3">
            <Link href={startJobHref}>
              <Button size="lg" variant="cta">
                Get quotes
              </Button>
            </Link>
            <Link href={joinTradieHref}>
              <Button size="lg">List your business</Button>
            </Link>
          </div>

          <div className="flex flex-wrap gap-4 text-sm text-foreground/80">
            <span className="rounded-lg border border-cyan-300/75 bg-cyan-50/95 px-3 py-1.5 text-cyan-900 dark:border-cyan-700/70 dark:bg-cyan-900/30 dark:text-cyan-100">
              {categoriesCount}+ service categories
            </span>
            <span className="rounded-lg border border-violet-300/75 bg-violet-50/95 px-3 py-1.5 text-violet-900 dark:border-violet-700/70 dark:bg-violet-900/30 dark:text-violet-100">
              {tradiesCount}+ tradie profiles
            </span>
          </div>
        </div>

        <Card className="border-white/65 bg-white/90 shadow-[var(--soft-shadow)] backdrop-blur-sm dark:border-white/20 dark:bg-slate-900/80">
          <CardContent className="space-y-4 p-5">
            <p className="text-base font-semibold text-foreground">Quick start your request</p>

            <FormField
              label="What do you need help with?"
              htmlFor="hero-job-need"
              hint="Try: leaking tap, bathroom renovation, electrical fault"
            >
              <JobTypeAutocompleteInput
                id="hero-job-need"
                value={jobNeed}
                categories={categories}
                onChange={setJobNeed}
                onSelect={(selection) => {
                  setCategoryHint(selection.categorySlugHint);
                }}
              />
            </FormField>

            <FormField
              label="Suburb or postcode"
              htmlFor="hero-location"
              hint="Australian suburb and postcode suggestions"
            >
              <LocationAutocompleteInput
                id="hero-location"
                value={locationQuery}
                onChange={setLocationQuery}
                onSelect={(location) => {
                  setSelectedLocation(location);
                }}
                placeholder="e.g. Parramatta or 2150"
              />
            </FormField>

            {selectedLocation ? (
              <p className="rounded-lg border border-emerald-300/60 bg-emerald-50/90 px-3 py-2 text-sm text-emerald-800 dark:border-emerald-700/60 dark:bg-emerald-900/25 dark:text-emerald-200">
                Selected area: {selectedLocation.suburb}, {selectedLocation.state}{" "}
                {selectedLocation.postcode}
              </p>
            ) : null}

            <div className="grid grid-cols-2 gap-2">
              <Link href={startJobHref}>
                <Button className="w-full" size="lg" variant="cta">
                  Get quotes
                </Button>
              </Link>
              <Link href="/for-tradies">
                <Button className="w-full" size="lg" variant="outline">
                  For tradies
                </Button>
              </Link>
            </div>
          </CardContent>
        </Card>
      </div>
    </section>
  );
}
