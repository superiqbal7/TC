import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { MatchReasonNote } from "@/components/jobs/match-reason-note";
import { MatchScoreBadge } from "@/components/jobs/match-score-badge";
import { JobStatusBadge } from "@/components/jobs/job-status-badge";
import type { JobMatchForCustomer } from "@/lib/api/matching";

interface MatchedTradieCardProps {
  match: JobMatchForCustomer;
}

export function MatchedTradieCard({ match }: MatchedTradieCardProps) {
  return (
    <Card>
      <CardHeader className="space-y-2">
        <div className="flex items-start justify-between gap-3">
          <div>
            <CardTitle className="text-base">{match.tradie.business_name}</CardTitle>
            <p className="text-xs text-muted-foreground">
              Rating {match.tradie.rating.toFixed(1)}
            </p>
          </div>
          <JobStatusBadge status={match.status} />
        </div>
        <MatchScoreBadge score={match.lead_score || match.match_score} />
      </CardHeader>
      <CardContent className="space-y-2 text-sm">
        <p className="text-muted-foreground">
          {match.tradie.description || "No tradie description provided."}
        </p>
        <p>
          <span className="font-medium">Phone:</span> {match.tradie.phone || "Not provided"}
        </p>
        <p>
          <span className="font-medium">Website:</span> {match.tradie.website || "Not provided"}
        </p>
        <MatchReasonNote reason={match.lead_reason || match.match_reason} />
      </CardContent>
    </Card>
  );
}
