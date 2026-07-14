import Link from "next/link";

import { LeadPriorityBadge } from "@/components/leads/lead-priority-badge";
import { JobStatusBadge } from "@/components/jobs/job-status-badge";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import type { TradieJobMatch } from "@/lib/api/matching";

interface LeadSummaryCardProps {
  lead: TradieJobMatch;
  href?: string;
}

export function LeadSummaryCard({ lead, href = `/tradie/leads/${lead.id}` }: LeadSummaryCardProps) {
  return (
    <Card>
      <CardHeader className="space-y-3">
        <div className="flex items-start justify-between gap-3">
          <div>
            <CardTitle className="text-base">{lead.job.title}</CardTitle>
            <p className="text-xs text-muted-foreground">
              {lead.job.suburb} {lead.job.postcode}
            </p>
          </div>
          <JobStatusBadge status={lead.job.status} />
        </div>
        <div className="flex items-center justify-between gap-3">
          <p className="text-2xl font-semibold text-foreground">{lead.lead_score}%</p>
          <LeadPriorityBadge score={lead.lead_score} />
        </div>
      </CardHeader>
      <CardContent className="space-y-3 text-sm">
        <p className="line-clamp-2 text-muted-foreground">{lead.job.description}</p>
        <p className="text-xs text-muted-foreground">Reason: {lead.lead_reason || lead.match_reason}</p>
        <Link href={href} className="inline-flex rounded-lg border border-border px-3 py-1.5 text-xs font-semibold text-foreground transition-colors hover:bg-secondary">
          Open lead
        </Link>
      </CardContent>
    </Card>
  );
}
