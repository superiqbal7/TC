import { Card, CardContent, CardHeader } from "@/components/ui/card";

interface RecommendationCardProps {
  jobType: string;
  review: string;
  customer: string;
  location: string;
  dateLabel: string;
}

export function RecommendationCard({
  jobType,
  review,
  customer,
  location,
  dateLabel,
}: RecommendationCardProps) {
  return (
    <Card className="h-full border-border bg-card">
      <CardHeader className="pb-2">
        <p className="text-xs font-semibold uppercase tracking-[0.14em] text-primary">{jobType}</p>
      </CardHeader>
      <CardContent className="space-y-3">
        <p className="text-[1rem] leading-relaxed text-foreground">&ldquo;{review}&rdquo;</p>
        <div className="border-t border-border/70 pt-3 text-sm text-muted-foreground">
          <p className="font-semibold text-foreground">{customer}</p>
          <p>
            {location} • {dateLabel}
          </p>
        </div>
      </CardContent>
    </Card>
  );
}
