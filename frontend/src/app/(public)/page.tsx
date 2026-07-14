"use client";

import Link from "next/link";
import { useEffect, useMemo, useState } from "react";

import { ErrorMessage } from "@/components/feedback/error-message";
import { CardSkeleton } from "@/components/feedback/loading-skeleton";
import { PageContainer } from "@/components/layout/page-container";
import { CTASection } from "@/components/marketing/cta-section";
import { DemoDashboardCard } from "@/components/marketing/demo-dashboard-card";
import { FeaturedTradieCard } from "@/components/marketing/featured-tradie-card";
import { HeroSection } from "@/components/marketing/hero-section";
import { PopularJobsCarousel } from "@/components/marketing/popular-jobs-carousel";
import { RecommendationCard } from "@/components/marketing/recommendation-card";
import { ResourceCard } from "@/components/marketing/resource-card";
import { TrustCard } from "@/components/marketing/trust-card";
import { CategoryFeatureCard } from "@/components/marketing/category-feature-card";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { getCategories, type Category } from "@/lib/api/categories";
import { APIClientError } from "@/lib/api/client";
import { popularJobTypes } from "@/lib/discovery/popular-jobs";
import { useFeatureFlag } from "@/lib/feature-flags";
import { getTradies, type TradieProfile } from "@/lib/api/tradies";

const resources = [
  {
    title: "Bathroom renovation planning guide",
    description: "Scope, timeline, and budget tips before you request quotes.",
  },
  {
    title: "Kitchen renovation checklist",
    description: "A practical checklist to avoid delays and hidden costs.",
  },
  {
    title: "Pool fencing compliance basics",
    description: "Understand key safety checks before booking a tradie.",
  },
  {
    title: "House extension cost guide",
    description: "Typical budget ranges and what can change final pricing.",
  },
  {
    title: "Window replacement article",
    description: "Compare repair vs replacement and common material options.",
  },
  {
    title: "Renovation quote comparison tips",
    description: "How to compare quotes fairly and choose with confidence.",
  },
];

const testimonials = [
  {
    jobType: "Plumbing",
    review:
      "I posted in under 5 minutes and got clear quotes the same day. The comparison was easy to understand.",
    customer: "S. Patel",
    location: "Parramatta, NSW",
    dateLabel: "2 days ago",
  },
  {
    jobType: "Electrical",
    review:
      "The tradie was verified and arrived on time. The process felt much more reliable than random marketplace browsing.",
    customer: "M. Brooks",
    location: "Ryde, NSW",
    dateLabel: "1 week ago",
  },
  {
    jobType: "Garden Maintenance",
    review:
      "Great for non-technical users. The steps were simple and I knew exactly what to do next.",
    customer: "L. Tran",
    location: "Chatswood, NSW",
    dateLabel: "10 days ago",
  },
];

const trustItems = [
  {
    icon: "🛡️",
    title: "Verified tradie checks",
    detail: "Verification and review moderation layers help keep quality visible.",
  },
  {
    icon: "📞",
    title: "Customer support",
    detail: "Support-first messaging and clear next steps for every major flow.",
  },
  {
    icon: "📋",
    title: "Licensed/registered messaging",
    detail: "Profiles can communicate licensing context and trust signals clearly.",
  },
  {
    icon: "⭐",
    title: "Review-driven recommendations",
    detail: "Public rating summaries make provider comparison faster and safer.",
  },
];

export default function HomePage() {
  const demoDashboardsEnabled = useFeatureFlag("demo_dashboards", true);
  const articlesResourcesEnabled = useFeatureFlag("articles_resources_section", true);
  const recommendationsEnabled = useFeatureFlag(
    "recommendations_testimonials_section",
    true
  );

  const [categories, setCategories] = useState<Category[]>([]);
  const [featuredTradies, setFeaturedTradies] = useState<TradieProfile[]>([]);
  const [isLoading, setIsLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let isActive = true;

    async function loadHomeData() {
      setIsLoading(true);
      setError(null);
      try {
        const [categoriesResponse, tradiesResponse] = await Promise.all([
          getCategories(1, 24),
          getTradies({ page: 1, limit: 6, sort: "featured" }),
        ]);

        if (!isActive) {
          return;
        }

        setCategories(categoriesResponse.data.items);
        setFeaturedTradies(tradiesResponse.data.items.slice(0, 3));
      } catch (loadError) {
        if (!isActive) {
          return;
        }

        if (loadError instanceof APIClientError) {
          setError(loadError.message);
        } else {
          setError("Failed to load marketplace highlights.");
        }
      } finally {
        if (isActive) {
          setIsLoading(false);
        }
      }
    }

    loadHomeData();
    return () => {
      isActive = false;
    };
  }, []);

  const totalTradieCount = useMemo(() => {
    if (featuredTradies.length === 0) {
      return 0;
    }
    return Math.max(featuredTradies.length, 25);
  }, [featuredTradies.length]);

  return (
    <PageContainer className="space-y-20 pb-24 sm:space-y-24">
      <HeroSection
        categories={categories}
        categoriesCount={Math.max(categories.length, 10)}
        tradiesCount={totalTradieCount}
      />

      <section className="space-y-6 rounded-3xl border border-border/80 bg-card/75 p-6 sm:p-8">
        <SectionHeading
          eyebrow="Most popular jobs"
          title="Browse common job types customers request"
          description="Use these quick-entry cards to start a guided request with less typing."
        />
        <PopularJobsCarousel jobs={popularJobTypes} />
      </section>

      <section className="space-y-6">
        <SectionHeading
          eyebrow="How TradieConnect works"
          title="A simpler 3-step journey"
          description="Designed for speed and clarity so customers can act with confidence."
        />
        <div className="grid gap-4 md:grid-cols-3">
          <StepCard
            number="1"
            title="Tell us what you need"
            detail="Use our guided steps to describe your job and preferred timing."
          />
          <StepCard
            number="2"
            title="Get multiple quotes"
            detail="Relevant tradies receive your request and send clear quotes."
          />
          <StepCard
            number="3"
            title="Choose the best tradie"
            detail="Compare pricing, reviews, and trust signals before deciding."
          />
        </div>
      </section>

      <section className="space-y-6">
        <SectionHeading
          eyebrow="Featured categories"
          title="Start with the right service area"
          description="Jump directly into categories to discover providers quickly."
        />
        {error ? <ErrorMessage message={error} /> : null}
        {isLoading ? (
          <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
            {Array.from({ length: 8 }).map((_, index) => (
              <CardSkeleton key={index} lines={2} />
            ))}
          </div>
        ) : (
          <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
            {categories.slice(0, 8).map((category) => (
              <CategoryFeatureCard key={category.id} category={category} />
            ))}
          </div>
        )}
      </section>

      <section className="space-y-6">
        <Card
          className="border-primary/20 !bg-primary text-white"
          style={{ backgroundImage: "var(--panel-gradient)" }}
        >
          <CardContent className="grid gap-6 px-6 py-8 sm:px-8 md:grid-cols-[1.25fr_0.95fr] md:items-center">
            <div className="space-y-3">
              <p className="text-xs font-semibold uppercase tracking-[0.14em] text-white/95">
                For tradies & businesses
              </p>
              <h2 className="text-3xl font-semibold tracking-tight sm:text-4xl">
                Connect with more local clients and manage leads in one place.
              </h2>
              <p className="text-base text-white/95">
                Get higher-quality leads, spend less time on admin, and build trust through verified
                profiles and customer reviews.
              </p>
              <div className="flex flex-wrap gap-3">
                <Link href="/join-tradie">
                  <Button variant="cta">List your business</Button>
                </Link>
                <Link href="/for-tradies">
                  <Button
                    variant="outline"
                    className="border-white/45 bg-white/15 text-white hover:bg-white/26"
                  >
                    How it works
                  </Button>
                </Link>
              </div>
            </div>

            <div className="space-y-3">
              <MiniStat title="New local leads this week" value="74" />
              <MiniStat title="Average quote response time" value="2.4h" />
              <MiniStat title="Verified tradies in network" value="120+" />
            </div>
          </CardContent>
        </Card>
      </section>

      <section className="space-y-6 rounded-3xl border border-border/80 bg-card/65 p-6 sm:p-8">
        <SectionHeading
          eyebrow="Trust and support"
          title="Confidence built into every step"
          description="Support, verification, and review transparency are visible from first click."
        />
        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
          {trustItems.map((item) => (
            <TrustCard key={item.title} icon={item.icon} title={item.title} detail={item.detail} />
          ))}
        </div>
      </section>

      {recommendationsEnabled ? (
        <section className="space-y-6">
          <SectionHeading
            eyebrow="Recommendations"
            title="What customers are saying"
            description="Sample review cards show how trust and social proof will appear publicly."
          />
          <div className="grid gap-4 lg:grid-cols-3">
            {testimonials.map((testimonial) => (
              <RecommendationCard
                key={`${testimonial.customer}-${testimonial.jobType}`}
                jobType={testimonial.jobType}
                review={testimonial.review}
                customer={testimonial.customer}
                location={testimonial.location}
                dateLabel={testimonial.dateLabel}
              />
            ))}
          </div>
        </section>
      ) : null}

      {articlesResourcesEnabled ? (
        <section className="space-y-6 rounded-3xl border border-border/80 bg-card/65 p-6 sm:p-8">
          <SectionHeading
            eyebrow="Resources and cost guides"
            title="Helpful articles for better planning"
            description="Educational content helps customers define scope before requesting quotes."
          />
          <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
            {resources.map((resource) => (
              <ResourceCard
                key={resource.title}
                title={resource.title}
                description={resource.description}
              />
            ))}
          </div>
        </section>
      ) : null}

      <section className="space-y-6">
        <SectionHeading
          eyebrow="Tradie recommendations"
          title="Featured tradies and sample businesses"
          description="Browse trusted providers before you commit."
        />
        {isLoading ? (
          <div className="grid gap-4 lg:grid-cols-3">
            {Array.from({ length: 3 }).map((_, index) => (
              <CardSkeleton key={index} lines={3} />
            ))}
          </div>
        ) : featuredTradies.length > 0 ? (
          <div className="grid gap-4 lg:grid-cols-3">
            {featuredTradies.map((tradie) => (
              <FeaturedTradieCard key={tradie.id} tradie={tradie} />
            ))}
          </div>
        ) : (
          <p className="rounded-2xl border border-border/80 bg-card/95 p-6 text-sm text-muted-foreground">
            Tradie highlights will appear here once tradie profiles are available.
          </p>
        )}
      </section>

      {demoDashboardsEnabled ? (
        <section className="space-y-6 rounded-3xl border border-border/80 bg-card/65 p-6 sm:p-8">
          <SectionHeading
            eyebrow="Preview mode"
            title="Explore the platform before logging in"
            description="Read-only previews show jobs, leads, and quote workflows."
          />

          <div className="grid gap-4 lg:grid-cols-3">
            <DemoDashboardCard
              title="Customer job dashboard"
              description="Track jobs, compare quotes, and manage reviews."
              href="/preview/customer-dashboard"
              stats={[
                { label: "Open jobs", value: "3" },
                { label: "Quotes received", value: "12" },
                { label: "Avg response", value: "2.4h" },
                { label: "Completed", value: "9" },
              ]}
            />
            <DemoDashboardCard
              title="Tradie lead inbox"
              description="Review matched leads, submit quotes, and monitor wins."
              href="/preview/tradie-dashboard"
              stats={[
                { label: "New leads", value: "8" },
                { label: "Quotes sent", value: "21" },
                { label: "Acceptance rate", value: "39%" },
                { label: "Rating", value: "4.8" },
              ]}
            />
            <DemoDashboardCard
              title="Business performance summary"
              description="See team-level pipeline and marketplace performance."
              href="/preview/business-dashboard"
              stats={[
                { label: "Active team", value: "6" },
                { label: "Monthly leads", value: "74" },
                { label: "Booked jobs", value: "26" },
                { label: "Revenue trend", value: "+18%" },
              ]}
            />
          </div>
        </section>
      ) : null}

      <CTASection />
    </PageContainer>
  );
}

function SectionHeading({
  eyebrow,
  title,
  description,
}: {
  eyebrow: string;
  title: string;
  description?: string;
}) {
  return (
    <div className="max-w-3xl space-y-3">
      <p className="text-xs font-semibold uppercase tracking-[0.14em] text-primary">{eyebrow}</p>
      <h2 className="text-3xl font-semibold tracking-tight text-foreground sm:text-4xl">{title}</h2>
      {description ? (
        <p className="text-[1.03rem] leading-relaxed text-muted-foreground sm:text-[1.08rem]">
          {description}
        </p>
      ) : null}
    </div>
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
    <Card className="h-full border-border bg-card">
      <CardHeader className="space-y-2">
        <p className="inline-flex size-8 items-center justify-center rounded-full bg-secondary text-sm font-semibold text-secondary-foreground">
          {number}
        </p>
        <CardTitle className="text-xl">{title}</CardTitle>
      </CardHeader>
      <CardContent>
        <p className="text-[0.98rem] text-muted-foreground">{detail}</p>
      </CardContent>
    </Card>
  );
}

function MiniStat({ title, value }: { title: string; value: string }) {
  return (
    <div className="rounded-xl border border-white/35 bg-white/16 p-3">
      <p className="text-sm text-white/92">{title}</p>
      <p className="mt-1 text-2xl font-semibold text-white">{value}</p>
    </div>
  );
}
