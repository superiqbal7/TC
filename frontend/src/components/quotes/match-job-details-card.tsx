import { JobStatusBadge } from "@/components/jobs/job-status-badge";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import type { Job } from "@/lib/api/jobs";

interface MatchJobDetailsCardProps {
  job: Job;
}

export function MatchJobDetailsCard({ job }: MatchJobDetailsCardProps) {
  return (
    <Card>
      <CardHeader className="flex flex-row items-start justify-between gap-3">
        <CardTitle>{job.title}</CardTitle>
        <JobStatusBadge status={job.status} />
      </CardHeader>
      <CardContent className="space-y-3 text-sm">
        <p className="text-muted-foreground">{job.description}</p>

        <div className="grid gap-2 sm:grid-cols-2">
          <p>
            <span className="font-medium">Category ID:</span> {job.category_id}
          </p>
          <p>
            <span className="font-medium">Urgency:</span> {job.urgency.replace("_", " ")}
          </p>
          <p>
            <span className="font-medium">Preferred Time:</span> {job.preferred_time || "Not provided"}
          </p>
          <p>
            <span className="font-medium">Property Type:</span> {job.property_type}
          </p>
          <p>
            <span className="font-medium">Location:</span> {job.suburb} {job.postcode}
          </p>
          <p>
            <span className="font-medium">Budget:</span>{" "}
            {job.budget_min !== null || job.budget_max !== null
              ? `${job.budget_min ?? "-"} to ${job.budget_max ?? "-"}`
              : "Not provided"}
          </p>
        </div>
      </CardContent>
    </Card>
  );
}
