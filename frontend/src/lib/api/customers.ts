import { apiClient } from "@/lib/api/client";
import type { APIResponseEnvelope } from "@/lib/api/types";

export interface CustomerProfile {
  id: string;
  user_id: number;
  first_name: string;
  last_name: string;
  phone: string;
  suburb: string;
  postcode: string;
  created_at: string;
  updated_at: string;
}

export interface UpsertCustomerProfileInput {
  first_name: string;
  last_name: string;
  phone: string;
  suburb: string;
  postcode: string;
}

export async function getCustomerProfile(token: string) {
  return apiClient.get<APIResponseEnvelope<CustomerProfile>>(
    "/api/v1/customers/profile",
    { token }
  );
}

export async function createCustomerProfile(
  input: UpsertCustomerProfileInput,
  token: string
) {
  return apiClient.post<
    APIResponseEnvelope<CustomerProfile>,
    UpsertCustomerProfileInput
  >("/api/v1/customers/profile", input, { token });
}

export async function updateCustomerProfile(
  input: UpsertCustomerProfileInput,
  token: string
) {
  return apiClient.put<APIResponseEnvelope<CustomerProfile>, UpsertCustomerProfileInput>(
    "/api/v1/customers/profile",
    input,
    { token }
  );
}
