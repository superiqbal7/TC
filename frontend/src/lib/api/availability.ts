import { apiClient } from "@/lib/api/client";
import type { APIResponseEnvelope } from "@/lib/api/types";

export type AvailabilityLevel = "high" | "medium" | "low";

export interface CategoryAvailabilityItem {
  category_id: number;
  category_name: string;
  category_slug: string;
  availability_level: AvailabilityLevel;
  availability_score: number;
  active_tradies: number;
  recent_jobs: number;
  recent_quotes: number;
  lead_acceptance_rate: number;
  job_completion_rate: number;
  avg_response_minutes?: number;
}

export interface CategoryAvailabilityResponse {
  enabled: boolean;
  location: {
    suburb?: string;
    postcode?: string;
  };
  items: CategoryAvailabilityItem[];
}

export interface SuburbAvailabilityItem {
  suburb: string;
  postcode: string;
  availability_level: AvailabilityLevel;
  availability_score: number;
  active_tradies: number;
  recent_jobs: number;
  recent_quotes: number;
  lead_acceptance_rate: number;
  job_completion_rate: number;
  avg_response_minutes?: number;
}

export interface SuburbAvailabilityResponse {
  enabled: boolean;
  category?: string;
  items: SuburbAvailabilityItem[];
}

export interface AvailabilitySnapshotResponse {
  enabled: boolean;
  location?: string;
  category?: string;
  category_slug?: string;
  availability_level?: AvailabilityLevel;
  availability_score?: number;
  active_tradies?: number;
  recent_jobs?: number;
  recent_quotes?: number;
  lead_acceptance_rate?: number;
  job_completion_rate?: number;
  avg_response_minutes?: number;
}

export interface CategoryAvailabilityParams {
  suburb?: string;
  postcode?: string;
  limit?: number;
}

export interface SuburbAvailabilityParams {
  category?: string;
  limit?: number;
}

export interface AvailabilitySnapshotParams {
  category: string;
  suburb?: string;
  postcode?: string;
}

export async function getCategoryAvailability(params: CategoryAvailabilityParams = {}) {
  const query = new URLSearchParams();
  if (params.suburb) {
    query.set("suburb", params.suburb);
  }
  if (params.postcode) {
    query.set("postcode", params.postcode);
  }
  if (typeof params.limit === "number" && params.limit > 0) {
    query.set("limit", String(params.limit));
  }

  const suffix = query.toString();
  return apiClient.get<APIResponseEnvelope<CategoryAvailabilityResponse>>(
    `/api/v1/availability/categories${suffix ? `?${suffix}` : ""}`
  );
}

export async function getSuburbAvailability(params: SuburbAvailabilityParams = {}) {
  const query = new URLSearchParams();
  if (params.category) {
    query.set("category", params.category);
  }
  if (typeof params.limit === "number" && params.limit > 0) {
    query.set("limit", String(params.limit));
  }

  const suffix = query.toString();
  return apiClient.get<APIResponseEnvelope<SuburbAvailabilityResponse>>(
    `/api/v1/availability/suburbs${suffix ? `?${suffix}` : ""}`
  );
}

export async function getAvailabilitySnapshot(params: AvailabilitySnapshotParams) {
  const query = new URLSearchParams();
  query.set("category", params.category);
  if (params.suburb) {
    query.set("suburb", params.suburb);
  }
  if (params.postcode) {
    query.set("postcode", params.postcode);
  }

  return apiClient.get<APIResponseEnvelope<AvailabilitySnapshotResponse>>(
    `/api/v1/availability?${query.toString()}`
  );
}
