import { apiClient } from "@/lib/api/client";
import type { APIResponseEnvelope } from "@/lib/api/types";

export type JobUrgency = "urgent" | "within_week" | "flexible";
export type JobPropertyType = "house" | "apartment" | "commercial" | "other";
export type JobStatus = "open" | "cancelled" | "completed";

export interface Job {
  id: string;
  customer_id: string;
  category_id: number;
  title: string;
  description: string;
  urgency: JobUrgency;
  preferred_time: string;
  suburb: string;
  postcode: string;
  budget_min: number | null;
  budget_max: number | null;
  property_type: JobPropertyType;
  status: JobStatus;
  created_at: string;
  updated_at: string;
}

export interface CreateJobInput {
  title: string;
  description: string;
  category_id: number;
  urgency: JobUrgency;
  preferred_time: string;
  suburb: string;
  postcode: string;
  budget_min?: number;
  budget_max?: number;
  property_type: JobPropertyType;
}

export interface UpdateJobInput extends CreateJobInput {
  status?: JobStatus;
}

export interface JobList {
  items: Job[];
  page: number;
  page_size: number;
  total: number;
}

export async function createJob(input: CreateJobInput, token: string) {
  return apiClient.post<APIResponseEnvelope<Job>, CreateJobInput>(
    "/api/v1/jobs",
    input,
    { token }
  );
}

export async function getJobs(token: string, page = 1, pageSize = 20) {
  const query = new URLSearchParams({
    page: String(page),
    pageSize: String(pageSize),
  });

  return apiClient.get<APIResponseEnvelope<JobList>>(`/api/v1/jobs?${query.toString()}`, {
    token,
  });
}

export async function getJobById(id: string, token: string) {
  return apiClient.get<APIResponseEnvelope<Job>>(`/api/v1/jobs/${id}`, { token });
}

export async function updateJob(id: string, input: UpdateJobInput, token: string) {
  return apiClient.put<APIResponseEnvelope<Job>, UpdateJobInput>(
    `/api/v1/jobs/${id}`,
    input,
    { token }
  );
}
