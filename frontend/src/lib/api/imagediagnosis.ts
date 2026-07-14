import { apiClient } from "@/lib/api/client";
import type { APIResponseEnvelope } from "@/lib/api/types";

export interface ImageDiagnosisResponse {
  job_id: string;
  image_key: string;
  image_url?: string;
  possible_issues: string[];
  recommended_trades: string[];
  recommended_category_ids?: number[];
  confidence: number;
  analysis_status: "completed" | "skipped" | "unavailable";
  message: string;
  analysis_enabled: boolean;
  advisory_only: boolean;
}

export async function diagnoseJobImage(input: { image: File; jobID?: string }) {
  const formData = new FormData();
  formData.append("image", input.image);
  if (input.jobID && input.jobID.trim() !== "") {
    formData.append("job_id", input.jobID.trim());
  }

  return apiClient.postForm<APIResponseEnvelope<ImageDiagnosisResponse>>(
    "/api/v1/jobs/image-diagnosis",
    formData
  );
}

