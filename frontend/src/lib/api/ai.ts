import { apiClient } from "@/lib/api/client";
import type { APIResponseEnvelope } from "@/lib/api/types";

export interface JobPlanRequest {
  description: string;
}

export interface JobPlanResponse {
  category: string;
  category_id?: number;
  subcategories: string[];
  urgency: "low" | "medium" | "high";
  estimated_duration: string;
  possible_causes: string[];
  suggested_questions: string[];
  advisory_only: boolean;
  source: "llm" | "fallback";
}

export async function planJob(input: JobPlanRequest) {
  return apiClient.post<APIResponseEnvelope<JobPlanResponse>, JobPlanRequest>(
    "/api/v1/ai/job-planner",
    input
  );
}
