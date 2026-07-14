import Link from "next/link";

import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { MatchReasonNote } from "@/components/jobs/match-reason-note";
import { MatchScoreBadge } from "@/components/jobs/match-score-badge";
import { JobStatusBadge } from "@/components/jobs/job-status-badge";
import type { TradieJobMatch } from "@/lib/api/matching";

interface MatchedJobCardProps {
  match: TradieJobMatch;
}

export function MatchedJobCard({ match }: MatchedJobCardProps) {
  return (
    <Card>
      <CardHeader className="space-y-2">
        <div className="flex items-start justify-between gap-3">
          <CardTitle className="text-base">{match.job.title}</CardTitle>
          <JobStatusBadge status={match.status} />
        </div>
        <MatchScoreBadge score={match.lead_score || match.match_score} />
      </CardHeader>
      <CardContent className="space-y-2 text-sm">
        <p className="text-muted-foreground">{match.job.description}</p>
        <p>
          <span className="font-medium">Location:</span> {match.job.suburb} {match.job.postcode}
        </p>
        <p>
          <span className="font-medium">Urgency:</span> {match.job.urgency.replace("_", " ")}
        </p>
        <MatchReasonNote reason={match.lead_reason || match.match_reason} />
        <Link href={`/tradie/leads/${match.id}`} className="inline-block font-medium underline">
          Open lead and quote
        </Link>
      </CardContent>
    </Card>
  );
}
