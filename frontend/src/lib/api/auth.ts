import { apiClient } from "@/lib/api/client";
import type { APIResponseEnvelope } from "@/lib/api/types";

export type AuthRole = "customer" | "tradie" | "admin";

export interface AuthUser {
  id: number;
  email: string;
  role: AuthRole;
}

export interface AuthPayload {
  token: string;
  expires_at: string;
  user: AuthUser;
}

export interface RegisterInput {
  email: string;
  password: string;
  role: "customer" | "tradie";
}

export interface LoginInput {
  email: string;
  password: string;
}

interface MePayload {
  user: AuthUser;
}

export async function register(input: RegisterInput) {
  return apiClient.post<APIResponseEnvelope<AuthPayload>, RegisterInput>(
    "/api/v1/auth/register",
    input
  );
}

export async function login(input: LoginInput) {
  return apiClient.post<APIResponseEnvelope<AuthPayload>, LoginInput>(
    "/api/v1/auth/login",
    input
  );
}

export async function getMe(token: string) {
  return apiClient.get<APIResponseEnvelope<MePayload>>("/api/v1/auth/me", {
    token,
  });
}
