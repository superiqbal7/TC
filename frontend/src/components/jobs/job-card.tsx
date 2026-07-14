import Link from "next/link";

import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { JobStatusBadge } from "@/components/jobs/job-status-badge";
import type { Job } from "@/lib/api/jobs";

interface JobCardProps {
  job: Job;
}

export function JobCard({ job }: JobCardProps) {
  return (
    <Card className="transition-shadow hover:shadow-md">
      <CardHeader className="flex flex-row items-start justify-between gap-3">
        <div className="space-y-1">
          <CardTitle className="text-lg">{job.title}</CardTitle>
          <p className="text-xs text-muted-foreground">
            {job.suburb} {job.postcode} • {new Date(job.created_at).toLocaleDateString()}
          </p>
        </div>
        <JobStatusBadge status={job.status} />
      </CardHeader>
      <CardContent className="space-y-3">
        <p className="line-clamp-2 text-sm text-muted-foreground">{job.description}</p>
        <Link href={`/customer/jobs/${job.id}`} className="text-sm font-medium underline">
          View details
        </Link>
      </CardContent>
    </Card>
  );
}
