import { apiClient } from "@/lib/api/client";
import type { APIResponseEnvelope } from "@/lib/api/types";
import type { Job } from "@/lib/api/jobs";

export type MatchStatus = "suggested" | "viewed" | "quoted" | "rejected";

export interface TradieSummary {
  id: string;
  business_name: string;
  description: string;
  phone: string;
  website: string;
  rating: number;
}

export interface JobMatchForCustomer {
  id: string;
  job_id: string;
  tradie_id: string;
  match_score: number;
  match_reason: string;
  lead_score: number;
  lead_reason: string;
  score_breakdown: ScoreBreakdown;
  routed_at?: string;
  status: MatchStatus;
  created_at: string;
  updated_at: string;
  tradie: TradieSummary;
}

export interface JobMatchesForCustomer {
  items: JobMatchForCustomer[];
}

export interface TradieJobMatch {
  id: string;
  job_id: string;
  tradie_id: string;
  match_score: number;
  match_reason: string;
  lead_score: number;
  lead_reason: string;
  score_breakdown: ScoreBreakdown;
  routed_at?: string;
  status: MatchStatus;
  created_at: string;
  updated_at: string;
  job: Job;
}

export interface ScoreBreakdown {
  category_fit: number;
  location_fit: number;
  rating_fit: number;
  response_fit: number;
  availability_fit: number;
  verification_fit: number;
}

export interface TradieMatchesList {
  items: TradieJobMatch[];
  page: number;
  page_size: number;
  total: number;
}

export async function getJobMatches(jobID: string, token: string) {
  return apiClient.get<APIResponseEnvelope<JobMatchesForCustomer>>(
    `/api/v1/jobs/${jobID}/matches`,
    { token }
  );
}

export async function getJobLeadMatches(jobID: string, token: string) {
  return apiClient.get<APIResponseEnvelope<JobMatchesForCustomer>>(
    `/api/v1/jobs/${jobID}/lead-matches`,
    { token }
  );
}

export async function getTradieMatches(token: string, page = 1, pageSize = 20) {
  const query = new URLSearchParams({
    page: String(page),
    pageSize: String(pageSize),
  });

  return apiClient.get<APIResponseEnvelope<TradieMatchesList>>(
    `/api/v1/tradie/matches?${query.toString()}`,
    { token }
  );
}

export async function getTradieLeads(token: string, page = 1, pageSize = 20) {
  const query = new URLSearchParams({
    page: String(page),
    pageSize: String(pageSize),
  });

  return apiClient.get<APIResponseEnvelope<TradieMatchesList>>(
    `/api/v1/tradie/leads?${query.toString()}`,
    { token }
  );
}

export async function getTradieMatchById(matchID: string, token: string) {
  return apiClient.get<APIResponseEnvelope<TradieJobMatch>>(
    `/api/v1/tradie/matches/${matchID}`,
    { token }
  );
}

export async function getTradieLeadById(matchID: string, token: string) {
  return apiClient.get<APIResponseEnvelope<TradieJobMatch>>(
    `/api/v1/tradie/leads/${matchID}`,
    { token }
  );
}

export async function getAdminJobLeadMatches(jobID: string, token: string) {
  return apiClient.get<APIResponseEnvelope<JobMatchesForCustomer>>(
    `/api/v1/admin/jobs/${jobID}/lead-matches`,
    { token }
  );
}
