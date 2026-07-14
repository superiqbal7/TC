import Link from "next/link";

import { FeaturedBadge } from "@/components/admin/featured-badge";
import { VerificationBadge } from "@/components/admin/verification-badge";
import { StarRatingDisplay } from "@/components/reviews/star-rating-display";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import type { TradieProfile } from "@/lib/api/tradies";

interface TradieCardProps {
  tradie: TradieProfile;
}

export function TradieCard({ tradie }: TradieCardProps) {
  const description =
    tradie.description.length > 140
      ? `${tradie.description.slice(0, 137).trimEnd()}...`
      : tradie.description;

  const serviceAreaSummary =
    tradie.service_areas.length === 0
      ? "No service areas listed"
      : tradie.service_areas
          .slice(0, 2)
          .map((area) => `${area.city} ${area.postcode}`)
          .join(", ");

  const extraAreaCount = Math.max(0, tradie.service_areas.length - 2);

  return (
    <Card className="h-full border-border/80 bg-card/95 shadow-[var(--soft-shadow)] transition-all hover:-translate-y-0.5 hover:border-primary/35">
      <CardHeader>
        <CardTitle className="text-lg">{tradie.business_name}</CardTitle>
      </CardHeader>
      <CardContent className="space-y-3">
        <p className="text-sm text-muted-foreground">
          {description || "No description provided yet."}
        </p>

        <div className="text-sm">
          <div className="mb-2 flex items-center gap-2">
            <VerificationBadge status={tradie.verification_status} />
            <FeaturedBadge isFeatured={tradie.is_featured} />
          </div>
          <div className="flex items-center gap-2">
            <span className="font-medium">Rating:</span>
            <StarRatingDisplay rating={tradie.rating} />
          </div>
          <p className="text-muted-foreground">
            {tradie.review_count} review{tradie.review_count === 1 ? "" : "s"}
          </p>
          <p>
            <span className="font-medium">Categories:</span>{" "}
            {tradie.categories.length > 0
              ? tradie.categories.map((category) => category.name).join(", ")
              : "None"}
          </p>
          <p>
            <span className="font-medium">Service areas:</span> {serviceAreaSummary}
            {extraAreaCount > 0 ? ` +${extraAreaCount} more` : ""}
          </p>
        </div>

        <Link
          href={`/tradies/${tradie.id}`}
          className="inline-flex rounded-lg border border-border px-3 py-1.5 text-sm font-medium text-foreground transition-colors hover:bg-muted"
        >
          View profile
        </Link>
      </CardContent>
    </Card>
  );
}
