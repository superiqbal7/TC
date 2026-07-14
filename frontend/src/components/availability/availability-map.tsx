import { EmptyStateCard } from "@/components/feedback/empty-state-card";
import {
  AvailabilityIndicator,
  categoryIndicatorProps,
  suburbIndicatorProps,
} from "@/components/availability/availability-indicator";
import type { CategoryAvailabilityItem, SuburbAvailabilityItem } from "@/lib/api/availability";

interface CategoryAvailabilityMapProps {
  title: string;
  description?: string;
  items: CategoryAvailabilityItem[];
  locationLabel?: string;
}

export function CategoryAvailabilityMap({
  title,
  description,
  items,
  locationLabel,
}: CategoryAvailabilityMapProps) {
  if (items.length === 0) {
    return (
      <EmptyStateCard
        title="No availability signals yet"
        description="We do not have enough marketplace activity for this location yet."
      />
    );
  }

  return (
    <section className="space-y-3">
      <div>
        <h3 className="text-lg font-semibold text-foreground">{title}</h3>
        {description ? <p className="text-sm text-muted-foreground">{description}</p> : null}
      </div>
      <div className="grid gap-3 md:grid-cols-2">
        {items.map((item) => (
          <AvailabilityIndicator
            key={`${item.category_id}-${item.category_slug}`}
            {...categoryIndicatorProps(item)}
            subtitle={locationLabel}
          />
        ))}
      </div>
    </section>
  );
}

interface SuburbAvailabilityMapProps {
  title: string;
  description?: string;
  items: SuburbAvailabilityItem[];
}

export function SuburbAvailabilityMap({
  title,
  description,
  items,
}: SuburbAvailabilityMapProps) {
  if (items.length === 0) {
    return (
      <EmptyStateCard
        title="No suburb availability signals"
        description="No suburb-level availability data is available for this filter yet."
      />
    );
  }

  return (
    <section className="space-y-3">
      <div>
        <h3 className="text-lg font-semibold text-foreground">{title}</h3>
        {description ? <p className="text-sm text-muted-foreground">{description}</p> : null}
      </div>
      <div className="grid gap-3 md:grid-cols-2">
        {items.map((item) => (
          <AvailabilityIndicator
            key={`${item.suburb}-${item.postcode}`}
            {...suburbIndicatorProps(item)}
          />
        ))}
      </div>
    </section>
  );
}
