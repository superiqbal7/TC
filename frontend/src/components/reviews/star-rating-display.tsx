import { cn } from "@/lib/utils";

interface StarRatingDisplayProps {
  rating: number;
  max?: number;
  showValue?: boolean;
  className?: string;
}

export function StarRatingDisplay({
  rating,
  max = 5,
  showValue = true,
  className,
}: StarRatingDisplayProps) {
  const normalizedRating = Number.isFinite(rating)
    ? Math.max(0, Math.min(max, rating))
    : 0;

  return (
    <div className={cn("inline-flex items-center gap-1.5", className)}>
      <div className="inline-flex items-center gap-1" aria-label={`Rating ${normalizedRating} out of ${max}`}>
        {Array.from({ length: max }).map((_, index) => {
          const filled = index + 1 <= Math.round(normalizedRating);
          return (
            <span
              key={index}
              className={cn(
                "text-base leading-none",
                filled ? "text-amber-500" : "text-zinc-300"
              )}
            >
              ★
            </span>
          );
        })}
      </div>
      {showValue ? <span className="text-sm text-muted-foreground">{normalizedRating.toFixed(1)}</span> : null}
    </div>
  );
}
