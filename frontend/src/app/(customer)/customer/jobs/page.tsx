"use client";

import Link from "next/link";
import { useCallback, useEffect, useState } from "react";

import { EmptyStateCard } from "@/components/feedback/empty-state-card";
import { ErrorMessage } from "@/components/feedback/error-message";
import { CardSkeleton, PageLoadingIndicator } from "@/components/feedback/loading-skeleton";
import { JobCard } from "@/components/jobs/job-card";
import { PageHeader } from "@/components/layout/page-header";
import { buttonVariants } from "@/components/ui/button";
import { useAuth } from "@/hooks/use-auth";
import { APIClientError } from "@/lib/api/client";
import { getJobs, type Job } from "@/lib/api/jobs";

export default function CustomerJobsPage() {
  const { session } = useAuth();
  const authToken = session?.token;

  const [jobs, setJobs] = useState<Job[]>([]);
  const [isLoading, setIsLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const loadJobs = useCallback(async () => {
    if (!authToken) {
      return;
    }
    const token = authToken;

    setIsLoading(true);
    setError(null);

    try {
      const response = await getJobs(token, 1, 50);
      setJobs(response.data.items);
    } catch (loadError) {
      if (loadError instanceof APIClientError) {
        setError(loadError.message);
      } else {
        setError("Failed to load jobs.");
      }
    } finally {
      setIsLoading(false);
    }
  }, [authToken]);

  useEffect(() => {
    loadJobs();
  }, [loadJobs]);

  return (
    <div className="space-y-6">
      <PageHeader
        title="My Jobs"
        description="Track and manage your posted jobs."
        actions={
          <Link href="/customer/jobs/new" className={buttonVariants({})}>
            New Job
          </Link>
        }
      />

      {error ? <ErrorMessage message={error} onRetry={loadJobs} /> : null}
      {isLoading ? <PageLoadingIndicator label="Loading your jobs..." /> : null}

      {!isLoading && jobs.length === 0 ? (
        <EmptyStateCard
          title="No jobs posted yet"
          description="Start by creating your first job request. TradieConnect will match relevant tradies based on your details."
          ctaLabel="Create job"
          ctaHref="/customer/jobs/new"
        />
      ) : null}

      <div className="grid gap-4 md:grid-cols-2">
        {isLoading
          ? Array.from({ length: 4 }).map((_, index) => <CardSkeleton key={index} lines={2} />)
          : jobs.map((job) => <JobCard key={job.id} job={job} />)}
      </div>
    </div>
  );
}
