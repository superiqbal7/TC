import Link from "next/link";

import { AvailabilityIndicator, categoryIndicatorProps } from "@/components/availability/availability-indicator";
import { Button } from "@/components/ui/button";
import type { CategoryAvailabilityItem } from "@/lib/api/availability";

interface CategoryAvailabilityCardProps {
  item: CategoryAvailabilityItem;
  locationLabel?: string;
  showCTA?: boolean;
}

export function CategoryAvailabilityCard({
  item,
  locationLabel,
  showCTA = false,
}: CategoryAvailabilityCardProps) {
  return (
    <div className="space-y-3">
      <AvailabilityIndicator
        {...categoryIndicatorProps(item)}
        subtitle={locationLabel}
        compact
      />
      {showCTA ? (
        <Link
          href={`/tradies?category=${encodeURIComponent(item.category_slug)}`}
          className="inline-flex"
        >
          <Button type="button" size="sm" variant="outline">
            View tradies
          </Button>
        </Link>
      ) : null}
    </div>
  );
}
