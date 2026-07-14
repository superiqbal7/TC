import type { ImageDiagnosisResponse } from "@/lib/api/imagediagnosis";

import { RecommendedTradesList } from "@/components/imagediagnosis/recommended-trades-list";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";

interface DiagnosisResultCardProps {
  result: ImageDiagnosisResponse;
  onUseSuggestedCategory?: (categoryID: number) => void;
}

export function DiagnosisResultCard({ result, onUseSuggestedCategory }: DiagnosisResultCardProps) {
  const canApplyCategory =
    typeof onUseSuggestedCategory === "function" &&
    Array.isArray(result.recommended_category_ids) &&
    result.recommended_category_ids.length > 0;

  return (
    <Card className="border-border/80 bg-card">
      <CardHeader className="space-y-2">
        <CardTitle className="text-base">Diagnosis results</CardTitle>
        <p className="text-sm text-muted-foreground">{result.message}</p>
      </CardHeader>
      <CardContent className="space-y-4 text-sm">
        <div className="grid gap-2 sm:grid-cols-2">
          <Summary label="Analysis status" value={result.analysis_status} />
          <Summary
            label="Confidence"
            value={result.confidence > 0 ? `${Math.round(result.confidence * 100)}%` : "N/A"}
          />
        </div>

        <div className="space-y-2">
          <p className="text-xs font-semibold uppercase tracking-[0.12em] text-primary">
            Possible issues
          </p>
          {result.possible_issues.length > 0 ? (
            <ul className="space-y-1 text-sm text-muted-foreground">
              {result.possible_issues.map((issue) => (
                <li key={issue}>• {issue}</li>
              ))}
            </ul>
          ) : (
            <p className="text-sm text-muted-foreground">
              No issue hints available. Please continue with manual details.
            </p>
          )}
        </div>

        <div className="space-y-2">
          <p className="text-xs font-semibold uppercase tracking-[0.12em] text-primary">
            Recommended tradies
          </p>
          <RecommendedTradesList trades={result.recommended_trades} />
        </div>

        {canApplyCategory ? (
          <Button
            type="button"
            variant="outline"
            onClick={() => onUseSuggestedCategory?.(result.recommended_category_ids?.[0] ?? 0)}
          >
            Use top category suggestion
          </Button>
        ) : null}
      </CardContent>
    </Card>
  );
}

function Summary({ label, value }: { label: string; value: string }) {
  return (
    <div className="rounded-lg border border-border bg-muted/30 p-3">
      <p className="text-xs font-semibold uppercase tracking-[0.1em] text-muted-foreground">
        {label}
      </p>
      <p className="mt-1 text-sm font-semibold text-foreground">{value}</p>
    </div>
  );
}

