import { apiClient } from "@/lib/api/client";
import type { APIResponseEnvelope } from "@/lib/api/types";

export interface TradieCategory {
  id: number;
  name: string;
  slug: string;
}

export interface ServiceArea {
  id?: number;
  city: string;
  postcode: string;
}

export interface TradieProfile {
  id: string;
  user_id: number;
  business_name: string;
  description: string;
  phone: string;
  website: string;
  verification_status: "pending" | "verified" | "rejected";
  is_featured: boolean;
  rating: number;
  review_count: number;
  categories: TradieCategory[];
  service_areas: ServiceArea[];
  created_at: string;
  updated_at: string;
}

export interface UpsertTradieProfileInput {
  business_name: string;
  description: string;
  phone: string;
  website: string;
  category_ids: number[];
  service_areas: ServiceArea[];
}

export interface TradieList {
  items: TradieProfile[];
  page: number;
  page_size: number;
  total: number;
}

export type TradieSort =
  | "featured"
  | "rating_desc"
  | "rating_asc"
  | "newest"
  | "name_asc"
  | "name_desc";

export interface GetTradiesParams {
  category?: string;
  suburb?: string;
  postcode?: string;
  min_rating?: number;
  verified?: boolean;
  featured?: boolean;
  search?: string;
  sort?: TradieSort;
  page?: number;
  limit?: number;
}

export async function getMyTradieProfile(token: string) {
  return apiClient.get<APIResponseEnvelope<TradieProfile>>("/api/v1/tradies/profile", {
    token,
  });
}

export async function createTradieProfile(
  input: UpsertTradieProfileInput,
  token: string
) {
  return apiClient.post<APIResponseEnvelope<TradieProfile>, UpsertTradieProfileInput>(
    "/api/v1/tradies/profile",
    input,
    { token }
  );
}

export async function updateTradieProfile(
  input: UpsertTradieProfileInput,
  token: string
) {
  return apiClient.put<APIResponseEnvelope<TradieProfile>, UpsertTradieProfileInput>(
    "/api/v1/tradies/profile",
    input,
    { token }
  );
}

export async function getTradies(params: GetTradiesParams = {}) {
  const query = new URLSearchParams();
  const page = params.page ?? 1;
  const limit = params.limit ?? 20;

  query.set("page", String(page));
  query.set("limit", String(limit));

  if (params.category) {
    query.set("category", params.category);
  }
  if (params.suburb) {
    query.set("suburb", params.suburb);
  }
  if (params.postcode) {
    query.set("postcode", params.postcode);
  }
  if (typeof params.min_rating === "number") {
    query.set("min_rating", String(params.min_rating));
  }
  if (params.verified) {
    query.set("verified", "true");
  }
  if (params.featured) {
    query.set("featured", "true");
  }
  if (params.search) {
    query.set("search", params.search);
  }
  if (params.sort) {
    query.set("sort", params.sort);
  }

  return apiClient.get<APIResponseEnvelope<TradieList>>(
    `/api/v1/tradies?${query.toString()}`
  );
}

export async function getTradieById(id: string) {
  return apiClient.get<APIResponseEnvelope<TradieProfile>>(`/api/v1/tradies/${id}`);
}
