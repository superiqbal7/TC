import { cn } from "@/lib/utils";

interface FeaturedBadgeProps {
  isFeatured: boolean;
}

export function FeaturedBadge({ isFeatured }: FeaturedBadgeProps) {
  return (
    <span
      className={cn(
        "inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium",
        isFeatured ? "bg-sky-100 text-sky-700" : "bg-muted text-muted-foreground"
      )}
    >
      {isFeatured ? "Featured" : "Standard"}
    </span>
  );
}
