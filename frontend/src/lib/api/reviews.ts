import { apiClient } from "@/lib/api/client";
import type { APIResponseEnvelope } from "@/lib/api/types";

export type ReviewStatus = "published" | "hidden" | "flagged";

export interface Review {
  id: string;
  job_id: string;
  customer_id: string;
  tradie_id: string;
  rating: number;
  title: string;
  comment: string;
  status: ReviewStatus;
  reviewer_name?: string;
  tradie_business_name?: string;
  job_title?: string;
  created_at: string;
  updated_at: string;
}

export interface TradieReviewsList {
  items: Review[];
  page: number;
  page_size: number;
  total: number;
}

export interface RatingSummary {
  tradie_id: string;
  average_rating: number;
  review_count: number;
}

export interface CreateReviewInput {
  job_id: string;
  rating: number;
  title: string;
  comment: string;
}

export interface AdminReviewsList {
  items: Review[];
  page: number;
  page_size: number;
  total: number;
}

export async function createReview(input: CreateReviewInput, token: string) {
  return apiClient.post<APIResponseEnvelope<Review>, CreateReviewInput>(
    "/api/v1/reviews",
    input,
    { token }
  );
}

export async function getMyJobReview(jobID: string, token: string) {
  return apiClient.get<APIResponseEnvelope<Review>>(`/api/v1/jobs/${jobID}/reviews/me`, {
    token,
  });
}

export async function getTradieReviews(tradieID: string, page = 1, pageSize = 20) {
  const query = new URLSearchParams({
    page: String(page),
    pageSize: String(pageSize),
  });

  return apiClient.get<APIResponseEnvelope<TradieReviewsList>>(
    `/api/v1/tradies/${tradieID}/reviews?${query.toString()}`
  );
}

export async function getTradieRatingSummary(tradieID: string) {
  return apiClient.get<APIResponseEnvelope<RatingSummary>>(
    `/api/v1/tradies/${tradieID}/rating-summary`
  );
}

export async function getAdminReviews(token: string, status?: ReviewStatus, page = 1, pageSize = 20) {
  const query = new URLSearchParams({
    page: String(page),
    pageSize: String(pageSize),
  });
  if (status) {
    query.set("status", status);
  }

  return apiClient.get<APIResponseEnvelope<AdminReviewsList>>(
    `/api/v1/admin/reviews?${query.toString()}`,
    { token }
  );
}

export async function hideReview(id: string, token: string) {
  return apiClient.post<APIResponseEnvelope<Review>, Record<string, never>>(
    `/api/v1/admin/reviews/${id}/hide`,
    {},
    { token }
  );
}

export async function publishReview(id: string, token: string) {
  return apiClient.post<APIResponseEnvelope<Review>, Record<string, never>>(
    `/api/v1/admin/reviews/${id}/publish`,
    {},
    { token }
  );
}
