import Link from "next/link";

import { FeaturedBadge } from "@/components/admin/featured-badge";
import { VerificationBadge } from "@/components/admin/verification-badge";
import { StarRatingDisplay } from "@/components/reviews/star-rating-display";
import type { TradieProfile } from "@/lib/api/tradies";

interface FeaturedTradieCardProps {
  tradie: TradieProfile;
}

export function FeaturedTradieCard({ tradie }: FeaturedTradieCardProps) {
  const locationSummary =
    tradie.service_areas.length > 0
      ? `${tradie.service_areas[0].city} ${tradie.service_areas[0].postcode}`.trim()
      : "Service area set after profile completion";

  return (
    <Link
      href={`/tradies/${tradie.id}`}
      className="block rounded-2xl border border-border bg-card p-4 shadow-[var(--soft-shadow)] transition-all hover:-translate-y-0.5 hover:border-primary/45 hover:shadow-[var(--hard-shadow)]"
    >
      <div className="flex items-start justify-between gap-3">
        <div>
          <p className="text-[1.02rem] font-semibold text-foreground">{tradie.business_name}</p>
          <p className="text-xs uppercase tracking-[0.12em] text-muted-foreground">
            {locationSummary}
          </p>
        </div>
        <div className="space-y-1">
          <VerificationBadge status={tradie.verification_status} />
          <FeaturedBadge isFeatured={tradie.is_featured} />
        </div>
      </div>

      <p className="mt-3 text-[0.96rem] text-muted-foreground line-clamp-2">
        {tradie.description || "Trusted local tradie profile."}
      </p>

      <div className="mt-4 flex items-center justify-between gap-3">
        <div className="flex items-center gap-2">
          <StarRatingDisplay rating={tradie.rating} />
          <span className="text-sm text-muted-foreground">
            {tradie.rating.toFixed(1)} ({tradie.review_count})
          </span>
        </div>
        <span className="text-xs font-semibold uppercase tracking-[0.12em] text-primary">
          View profile
        </span>
      </div>
    </Link>
  );
}
