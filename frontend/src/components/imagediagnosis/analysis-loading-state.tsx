import { Card, CardContent } from "@/components/ui/card";

interface AnalysisLoadingStateProps {
  label?: string;
}

export function AnalysisLoadingState({ label = "Analyzing image..." }: AnalysisLoadingStateProps) {
  return (
    <Card className="border-primary/25 bg-primary/5">
      <CardContent className="flex items-center gap-3 p-4">
        <span className="inline-block size-4 animate-spin rounded-full border-2 border-primary border-t-transparent" />
        <div className="space-y-1">
          <p className="text-sm font-semibold text-foreground">{label}</p>
          <p className="text-xs text-muted-foreground">
            We are generating advisory issue and trade suggestions.
          </p>
        </div>
      </CardContent>
    </Card>
  );
}

