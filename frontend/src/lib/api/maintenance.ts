import { apiClient } from "@/lib/api/client";
import type { APIResponseEnvelope } from "@/lib/api/types";

export type PropertyType = "house" | "apartment" | "townhouse" | "commercial" | "other";
export type MaintenanceTaskStatus = "upcoming" | "completed" | "overdue";

export interface PropertyProfile {
  id: string;
  user_id: number;
  property_type: PropertyType;
  bedrooms: number;
  bathrooms: number;
  year_built?: number;
  location: string;
  created_at: string;
  updated_at: string;
}

export interface MaintenanceTask {
  id: string;
  property_id: string;
  task_type: string;
  task_title: string;
  task_description: string;
  recommended_interval_months: number;
  last_completed_at?: string;
  next_due_at: string;
  status: MaintenanceTaskStatus;
  category_slug?: string;
  created_at: string;
  updated_at: string;
}

export interface CreatePropertyInput {
  property_type: PropertyType;
  bedrooms: number;
  bathrooms: number;
  year_built?: number;
  location: string;
}

export interface PropertiesListResponse {
  items: PropertyProfile[];
}

export interface MaintenanceTaskListResponse {
  items: MaintenanceTask[];
}

export interface GenerateMaintenancePlanResponse {
  property: PropertyProfile;
  generated_task_count: number;
  tasks: MaintenanceTask[];
}

export interface CompleteMaintenanceTaskInput {
  completed_at?: string;
}

export async function createProperty(input: CreatePropertyInput, token: string) {
  return apiClient.post<APIResponseEnvelope<PropertyProfile>, CreatePropertyInput>(
    "/api/v1/properties",
    input,
    { token }
  );
}

export async function getProperties(token: string) {
  return apiClient.get<APIResponseEnvelope<PropertiesListResponse>>("/api/v1/properties", {
    token,
  });
}

export async function getPropertyByID(propertyID: string, token: string) {
  return apiClient.get<APIResponseEnvelope<PropertyProfile>>(
    `/api/v1/properties/${propertyID}`,
    { token }
  );
}

export async function generateMaintenancePlan(propertyID: string, token: string) {
  return apiClient.post<APIResponseEnvelope<GenerateMaintenancePlanResponse>, Record<string, never>>(
    `/api/v1/properties/${propertyID}/generate-maintenance-plan`,
    {},
    { token }
  );
}

export async function getMaintenanceTasks(propertyID: string, token: string) {
  return apiClient.get<APIResponseEnvelope<MaintenanceTaskListResponse>>(
    `/api/v1/properties/${propertyID}/maintenance-tasks`,
    { token }
  );
}

export async function completeMaintenanceTask(
  taskID: string,
  token: string,
  input: CompleteMaintenanceTaskInput = {}
) {
  return apiClient.post<
    APIResponseEnvelope<{ task: MaintenanceTask }>,
    CompleteMaintenanceTaskInput
  >(`/api/v1/maintenance/${taskID}/complete`, input, { token });
}
