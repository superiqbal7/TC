import { apiClient } from "@/lib/api/client";
import type { APIResponseEnvelope } from "@/lib/api/types";

export type FeatureFlagKey =
  | "ai_job_planner"
  | "ai_maintenance_planner"
  | "instant_price_estimator"
  | "tradie_availability_heatmap"
  | "smart_quote_comparison"
  | "job_photo_ai_diagnosis"
  | "smart_lead_matching"
  | "materials_marketplace"
  | "tradie_scheduling"
  | "maintenance_plans"
  | "home_maintenance_subscription"
  | "guest_job_posting"
  | "guest_tradie_onboarding"
  | "demo_dashboards"
  | "theme_switcher"
  | "articles_resources_section"
  | "recommendations_testimonials_section";

export interface FeatureFlag {
  key: string;
  name: string;
  description: string;
  is_enabled: boolean;
  scope: string;
  config_json: Record<string, unknown>;
  created_at: string;
  updated_at: string;
}

export interface FeatureFlagsList {
  items: FeatureFlag[];
}

export interface UpdateFeatureFlagInput {
  is_enabled: boolean;
  config_json?: Record<string, unknown>;
}

export async function getFeatureFlags() {
  return apiClient.get<APIResponseEnvelope<FeatureFlagsList>>("/api/v1/feature-flags");
}

export async function getAdminFeatureFlags(token: string) {
  return apiClient.get<APIResponseEnvelope<FeatureFlagsList>>(
    "/api/v1/admin/feature-flags",
    { token }
  );
}

export async function updateFeatureFlag(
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
