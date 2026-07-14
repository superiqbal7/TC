"use client";

import { useEffect, useState } from "react";
import Link from "next/link";

import { AdminTableToolbar } from "@/components/admin/admin-table-toolbar";
import { EmptyStateCard } from "@/components/feedback/empty-state-card";
import { ErrorMessage } from "@/components/feedback/error-message";
import { PageLoadingIndicator, TableRowSkeleton } from "@/components/feedback/loading-skeleton";
import { JobStatusBadge } from "@/components/jobs/job-status-badge";
import { PageHeader } from "@/components/layout/page-header";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { useAuth } from "@/hooks/use-auth";
import { APIClientError } from "@/lib/api/client";
import { getAdminJobs, type AdminJob } from "@/lib/api/admin";

export default function AdminJobsPage() {
  const { session } = useAuth();
  const token = session?.token;

  const [jobs, setJobs] = useState<AdminJob[]>([]);
  const [isLoading, setIsLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (!token) {
      return;
    }
    const authToken = token;

    let isActive = true;
    async function loadJobs() {
      setIsLoading(true);
      setError(null);
      try {
        const response = await getAdminJobs(authToken, 1, 100);
        if (!isActive) {
          return;
        }
        setJobs(response.data.items);
      } catch (loadError) {
        if (!isActive) {
          return;
        }
        if (loadError instanceof APIClientError) {
          setError(loadError.message);
        } else {
          setError("Failed to load jobs moderation view.");
        }
      } finally {
        if (isActive) {
          setIsLoading(false);
        }
      }
    }

    loadJobs();
    return () => {
      isActive = false;
    };
  }, [token]);

  return (
    <div className="space-y-6">
      <PageHeader
        title="Jobs"
        description="Monitor marketplace job requests and lifecycle states."
      />

      {error ? <ErrorMessage message={error} /> : null}

      <Card>
        <CardHeader>
          <CardTitle>Job Queue</CardTitle>
        </CardHeader>
        <CardContent className="space-y-4">
          <AdminTableToolbar
            title="Recent jobs"
            description="MVP moderation view for job status and customer context."
          />

          {isLoading ? <PageLoadingIndicator label="Loading jobs..." /> : null}

          {!isLoading && jobs.length === 0 ? (
            <EmptyStateCard
              title="No jobs found"
              description="There are no jobs in the moderation queue for the current environment."
            />
          ) : null}

          {isLoading ? <TableRowSkeleton rows={6} cols={6} /> : null}

          {jobs.length > 0 && !isLoading ? (
            <div className="overflow-x-auto rounded-xl border border-border">
              <table className="min-w-full divide-y divide-border text-sm">
                <thead className="bg-muted/40">
                  <tr>
                    <th className="px-4 py-2.5 text-left font-semibold">Title</th>
                    <th className="px-4 py-2.5 text-left font-semibold">Category</th>
                    <th className="px-4 py-2.5 text-left font-semibold">Customer</th>
                    <th className="px-4 py-2.5 text-left font-semibold">Location</th>
                    <th className="px-4 py-2.5 text-left font-semibold">Status</th>
                    <th className="px-4 py-2.5 text-left font-semibold">Created</th>
                    <th className="px-4 py-2.5 text-left font-semibold">Action</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-border bg-card">
                  {jobs.map((job) => (
                    <tr key={job.id} className="transition-colors hover:bg-muted/35">
                      <td className="px-4 py-3">
                        <p className="font-semibold">{job.title}</p>
                        <p className="text-xs text-muted-foreground">{job.id}</p>
                      </td>
                      <td className="px-4 py-3">{job.category_name}</td>
                      <td className="px-4 py-3">
                        <p>{job.customer_name}</p>
                        <p className="text-xs text-muted-foreground">{job.customer_email}</p>
                      </td>
                      <td className="px-4 py-3">
                        {job.suburb} {job.postcode}
                      </td>
                      <td className="px-4 py-3">
                        <JobStatusBadge status={job.status} />
                      </td>
                      <td className="px-4 py-3 text-muted-foreground">
                        {new Date(job.created_at).toLocaleDateString()}
                      </td>
                      <td className="px-4 py-3">
                        <Link
                          href={`/admin/jobs/${job.id}/matches`}
                          className="inline-flex rounded-lg border border-border px-2.5 py-1.5 text-xs font-semibold text-foreground transition-colors hover:bg-secondary"
                        >
                          Lead matches
                        </Link>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          ) : null}
        </CardContent>
      </Card>
    </div>
  );
}
