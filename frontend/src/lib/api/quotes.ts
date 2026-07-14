import { apiClient } from "@/lib/api/client";
import type { APIResponseEnvelope } from "@/lib/api/types";

export type QuoteStatus = "submitted" | "accepted" | "rejected" | "withdrawn";

export interface Quote {
  id: string;
  job_id: string;
  tradie_id: string;
  amount: number;
  message: string;
  estimated_timeline: string;
  status: QuoteStatus;
  created_at: string;
  updated_at: string;
  tradie_business_name?: string;
  tradie_rating?: number;
}

export interface QuoteList {
  items: Quote[];
}

export interface QuoteComparisonRow {
  quote_id: string;
  tradie_id: string;
  tradie_name: string;
  price: number;
  rating: number;
  distance_km: number;
  response_time_minutes: number;
  completion_rate: number;
  status: QuoteStatus;
  score?: number;
  insights?: string[];
}

export interface QuoteComparison {
  quotes: QuoteComparisonRow[];
  recommended_quote_id?: string;
  comparison_enabled: boolean;
}

export interface SubmitQuoteInput {
  amount: number;
  message: string;
  estimated_timeline: string;
}

export async function submitQuote(matchID: string, payload: SubmitQuoteInput, token: string) {
  return apiClient.post<APIResponseEnvelope<Quote>, SubmitQuoteInput>(
    `/api/v1/tradie/leads/${matchID}/quotes`,
    payload,
    { token }
  );
}

export async function getTradieMatchQuote(matchID: string, token: string) {
  return apiClient.get<APIResponseEnvelope<Quote>>(`/api/v1/tradie/leads/${matchID}/quotes`, {
    token,
  });
}

export async function getJobQuotes(jobID: string, token: string) {
  return apiClient.get<APIResponseEnvelope<QuoteList>>(`/api/v1/jobs/${jobID}/quotes`, {
    token,
  });
}

export async function getJobQuoteComparison(jobID: string, token: string) {
  return apiClient.get<APIResponseEnvelope<QuoteComparison>>(
    `/api/v1/jobs/${jobID}/quote-comparison`,
    { token }
  );
}

export async function getQuoteByID(id: string, token: string) {
  return apiClient.get<APIResponseEnvelope<Quote>>(`/api/v1/quotes/${id}`, { token });
}

export async function acceptQuote(id: string, token: string) {
  return apiClient.post<APIResponseEnvelope<Quote>, Record<string, never>>(
    `/api/v1/quotes/${id}/accept`,
    {},
    { token }
  );
}

export async function rejectQuote(id: string, token: string) {
  return apiClient.post<APIResponseEnvelope<Quote>, Record<string, never>>(
    `/api/v1/quotes/${id}/reject`,
    {},
    { token }
  );
}
