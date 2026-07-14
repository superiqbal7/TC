import { APIClientError, apiClient } from "@/lib/api/client";
import type { APIResponseEnvelope } from "@/lib/api/types";
import type { Category, CreateCategoryInput, UpdateCategoryInput } from "@/lib/api/categories";
import type { Review, ReviewStatus } from "@/lib/api/reviews";
import type {
  FeatureFlag,
  FeatureFlagsList,
  UpdateFeatureFlagInput,
} from "@/lib/api/feature-flags";
export type { Review, ReviewStatus } from "@/lib/api/reviews";
export type { Category } from "@/lib/api/categories";
export type { FeatureFlag } from "@/lib/api/feature-flags";

export interface AdminDashboardSummary {
  total_users: number;
  total_tradies: number;
  total_jobs: number;
  total_reviews: number;
  pending_verifications: number;
  featured_tradies: number;
  published_reviews: number;
  hidden_or_flagged_reviews: number;
}

export interface AdminUsersList {
  items: AdminUser[];
  page: number;
  page_size: number;
  total: number;
}

export interface AdminUser {
  id: number;
  email: string;
  role: "customer" | "tradie" | "admin";
  created_at: string;
  updated_at: string;
}

export interface AdminTradie {
  id: string;
  user_id: number;
  user_email: string;
  business_name: string;
  verification_status: "pending" | "verified" | "rejected";
  is_featured: boolean;
  rating: number;
  review_count: number;
  created_at: string;
  updated_at: string;
}

export interface AdminTradiesList {
  items: AdminTradie[];
  page: number;
  page_size: number;
  total: number;
}

export interface AdminJob {
  id: string;
  title: string;
  category_id: number;
  category_name: string;
  customer_id: string;
  customer_name: string;
  customer_email: string;
  status: "open" | "cancelled" | "completed";
  suburb: string;
  postcode: string;
  created_at: string;
  updated_at: string;
}

export interface AdminJobsList {
  items: AdminJob[];
  page: number;
  page_size: number;
  total: number;
}

export interface AdminReviewsList {
  items: Review[];
  page: number;
  page_size: number;
  total: number;
}

export interface AdminCategoriesList {
  items: Category[];
  page: number;
  page_size: number;
  total: number;
}

export async function getAdminDashboardSummary(token: string) {
  return apiClient.get<APIResponseEnvelope<AdminDashboardSummary>>(
    "/api/v1/admin/dashboard/summary",
    { token }
  );
}

export async function getAdminUsers(
  token: string,
  role?: AdminUser["role"],
  page = 1,
  pageSize = 20
) {
  const query = new URLSearchParams({
    page: String(page),
    pageSize: String(pageSize),
  });
  if (role) {
    query.set("role", role);
  }

  return apiClient.get<APIResponseEnvelope<AdminUsersList>>(
    `/api/v1/admin/users?${query.toString()}`,
    { token }
  );
}

export async function getAdminUserById(id: number, token: string) {
  return apiClient.get<APIResponseEnvelope<AdminUser>>(`/api/v1/admin/users/${id}`, {
    token,
  });
}

export async function getAdminTradies(token: string, page = 1, pageSize = 20) {
  const query = new URLSearchParams({
    page: String(page),
    pageSize: String(pageSize),
  });
  return apiClient.get<APIResponseEnvelope<AdminTradiesList>>(
    `/api/v1/admin/tradies?${query.toString()}`,
    { token }
  );
}

export async function verifyTradie(id: string, token: string) {
  return apiClient.post<APIResponseEnvelope<AdminTradie>, Record<string, never>>(
    `/api/v1/admin/tradies/${id}/verify`,
    {},
    { token }
  );
}

export async function rejectTradie(id: string, token: string) {
  return apiClient.post<APIResponseEnvelope<AdminTradie>, Record<string, never>>(
    `/api/v1/admin/tradies/${id}/reject`,
    {},
    { token }
  );
}

export async function featureTradie(id: string, token: string) {
  return apiClient.post<APIResponseEnvelope<AdminTradie>, Record<string, never>>(
    `/api/v1/admin/tradies/${id}/feature`,
    {},
    { token }
  );
}

export async function unfeatureTradie(id: string, token: string) {
  return apiClient.post<APIResponseEnvelope<AdminTradie>, Record<string, never>>(
    `/api/v1/admin/tradies/${id}/unfeature`,
    {},
    { token }
  );
}

export async function getAdminJobs(token: string, page = 1, pageSize = 20) {
  const query = new URLSearchParams({
    page: String(page),
    pageSize: String(pageSize),
  });

  return apiClient.get<APIResponseEnvelope<AdminJobsList>>(
    `/api/v1/admin/jobs?${query.toString()}`,
    { token }
  );
}

export async function getAdminJobById(id: string, token: string) {
  return apiClient.get<APIResponseEnvelope<AdminJob>>(`/api/v1/admin/jobs/${id}`, {
    token,
  });
}

export async function getAdminReviews(
  token: string,
  status?: ReviewStatus,
  page = 1,
  pageSize = 20
) {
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

export async function getAdminCategories(token: string, page = 1, pageSize = 100) {
  const query = new URLSearchParams({
    page: String(page),
    pageSize: String(pageSize),
  });
  return apiClient.get<APIResponseEnvelope<AdminCategoriesList>>(
    `/api/v1/admin/categories?${query.toString()}`,
    { token }
  );
}

export async function createAdminCategory(input: CreateCategoryInput, token: string) {
  return apiClient.post<APIResponseEnvelope<Category>, CreateCategoryInput>(
    "/api/v1/admin/categories",
    input,
    { token }
  );
}

export async function updateAdminCategory(
  id: number,
  input: UpdateCategoryInput,
  token: string
) {
  return apiClient.put<APIResponseEnvelope<Category>, UpdateCategoryInput>(
    `/api/v1/admin/categories/${id}`,
    input,
    { token }
  );
}

export async function deleteAdminCategory(id: number, token: string) {
  return apiClient.delete<APIResponseEnvelope<{ id: number }>>(
    `/api/v1/admin/categories/${id}`,
    { token }
  );
}

export async function getAdminFeatureFlags(token: string) {
  const raw = await apiClient.get<APIResponseEnvelope<FeatureFlagsList> | FeatureFlagsList>(
    "/api/v1/admin/feature-flags",
    { token }
  );

  // Backward-compatible normalization in case a non-enveloped payload is returned.
  if (
    raw &&
    typeof raw === "object" &&
    "data" in raw &&
    raw.data &&
    typeof raw.data === "object" &&
    Array.isArray((raw.data as FeatureFlagsList).items)
  ) {
    return raw as APIResponseEnvelope<FeatureFlagsList>;
  }

  if (raw && typeof raw === "object" && "items" in raw && Array.isArray(raw.items)) {
    return {
      success: true,
      message: "ok",
      data: raw as FeatureFlagsList,
    } as APIResponseEnvelope<FeatureFlagsList>;
  }

  throw new APIClientError("Unexpected feature flags response format.", 500, raw);
}

export async function updateAdminFeatureFlag(
  key: string,
  input: UpdateFeatureFlagInput,
  token: string
) {
  return apiClient.put<APIResponseEnvelope<FeatureFlag>, UpdateFeatureFlagInput>(
    `/api/v1/admin/feature-flags/${encodeURIComponent(key)}`,
    input,
    { token }
  );
}
