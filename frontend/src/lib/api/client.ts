export type HTTPMethod = "GET" | "POST" | "PUT" | "DELETE";

interface RequestOptions<TBody = unknown> {
  method?: HTTPMethod;
  body?: TBody;
  headers?: HeadersInit;
  token?: string;
  signal?: AbortSignal;
  isFormData?: boolean;
}

export class APIClientError extends Error {
  status: number;
  details: unknown;

  constructor(message: string, status: number, details: unknown) {
    super(message);
    this.name = "APIClientError";
    this.status = status;
    this.details = details;
  }
}

// Default to 18080 because local `.env` runs the API there.
// `make frontend` still injects NEXT_PUBLIC_API_BASE_URL dynamically.
const API_BASE_URL =
  process.env.NEXT_PUBLIC_API_BASE_URL ?? "http://localhost:18080";
const API_TIMEOUT_MS = Number(process.env.NEXT_PUBLIC_API_TIMEOUT_MS ?? "8000");

async function request<TResponse, TBody = unknown>(
  path: string,
  options: RequestOptions<TBody> = {}
): Promise<TResponse> {
  const url = `${API_BASE_URL}${path}`;

  const headers = new Headers(options.headers);
  if (!options.isFormData) {
    headers.set("Content-Type", "application/json");
  }

  if (options.token) {
    headers.set("Authorization", `Bearer ${options.token}`);
  }

  let response: Response;
  let timeoutID: ReturnType<typeof setTimeout> | undefined;
  let timeoutController: AbortController | undefined;
  try {
    let signal = options.signal;
    if (!signal && Number.isFinite(API_TIMEOUT_MS) && API_TIMEOUT_MS > 0) {
      timeoutController = new AbortController();
      signal = timeoutController.signal;
      timeoutID = setTimeout(() => {
        timeoutController?.abort();
      }, API_TIMEOUT_MS);
    }

    response = await fetch(url, {
      method: options.method ?? "GET",
      headers,
      body: options.body
        ? options.isFormData
          ? (options.body as BodyInit)
          : JSON.stringify(options.body)
        : undefined,
      signal,
    });
  } catch (error) {
    if (error instanceof Error && error.name === "AbortError") {
      throw new APIClientError(
        `API request timed out after ${API_TIMEOUT_MS}ms (${path})`,
        0,
        null
      );
    }
    const message =
      error instanceof Error
        ? `Cannot reach API at ${API_BASE_URL}. ${error.message}`
        : `Cannot reach API at ${API_BASE_URL}.`;
    throw new APIClientError(message, 0, null);
  } finally {
    if (timeoutID) {
      clearTimeout(timeoutID);
    }
  }

  if (!response.ok) {
    let details: unknown = null;
    let message = `API request failed (${response.status})`;

    const rawBody = await response.text();
    if (rawBody.trim() !== "") {
      try {
        details = JSON.parse(rawBody);
      } catch {
        details = rawBody;
      }
    }

    if (
      details &&
      typeof details === "object" &&
      "message" in details &&
      typeof (details as { message: unknown }).message === "string"
    ) {
      message = (details as { message: string }).message;
    }

    throw new APIClientError(message, response.status, details);
  }

  if (response.status === 204) {
    return undefined as TResponse;
  }

  return (await response.json()) as TResponse;
}

export function get<TResponse>(path: string, options?: RequestOptions) {
  return request<TResponse>(path, { ...options, method: "GET" });
}

export function post<TResponse, TBody = unknown>(
  path: string,
  body: TBody,
  options?: RequestOptions<TBody>
) {
  return request<TResponse, TBody>(path, { ...options, method: "POST", body });
}

export function postForm<TResponse>(
  path: string,
  body: FormData,
  options?: RequestOptions<FormData>
) {
  return request<TResponse, FormData>(path, {
    ...options,
    method: "POST",
    body,
    isFormData: true,
  });
}

export function put<TResponse, TBody = unknown>(
  path: string,
  body: TBody,
  options?: RequestOptions<TBody>
) {
  return request<TResponse, TBody>(path, { ...options, method: "PUT", body });
}

function del<TResponse>(path: string, options?: RequestOptions) {
  return request<TResponse>(path, { ...options, method: "DELETE" });
}

export const apiClient = {
  get,
  post,
  postForm,
  put,
  delete: del,
};
