"use client";

import Link from "next/link";

import { Button } from "@/components/ui/button";
import { useFeatureFlag } from "@/lib/feature-flags";

export function CTASection() {
  const guestJobPostingEnabled = useFeatureFlag("guest_job_posting", true);
  const guestTradieOnboardingEnabled = useFeatureFlag("guest_tradie_onboarding", true);

  return (
    <section
      className="rounded-3xl border border-primary/25 bg-primary px-6 py-10 text-white shadow-[var(--hard-shadow)] sm:px-10"
      style={{ backgroundImage: "var(--panel-gradient)" }}
    >
      <div className="mx-auto grid max-w-[var(--surface-max-width)] gap-6 md:grid-cols-[1.3fr_0.9fr] md:items-center">
        <div className="space-y-2">
          <p className="text-xs font-semibold uppercase tracking-[0.14em] text-white/95">
            Ready to start?
          </p>
          <h2 className="text-3xl font-semibold tracking-tight sm:text-4xl">
            Post your job in minutes or join as a tradie today.
          </h2>
          <p className="text-base text-white/95">
            Guided flows keep things simple and help both sides get better outcomes faster.
          </p>
        </div>
        <div className="flex flex-wrap gap-3 md:justify-end">
          <Link href={guestJobPostingEnabled ? "/start-job" : "/auth/login?next=/customer/jobs/new"}>
            <Button variant="cta" size="lg">
              {guestJobPostingEnabled ? "Post a job now" : "Login to post a job"}
            </Button>
          </Link>
          <Link href={guestTradieOnboardingEnabled ? "/join-tradie" : "/auth/register"}>
            <Button
              variant="outline"
              size="lg"
              className="border-white/45 bg-white/15 text-white hover:bg-white/26"
            >
              {guestTradieOnboardingEnabled ? "Join as tradie" : "Create tradie account"}
            </Button>
          </Link>
        </div>
      </div>
    </section>
  );
}
