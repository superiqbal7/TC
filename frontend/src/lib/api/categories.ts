import { apiClient } from "@/lib/api/client";
import type { APIResponseEnvelope } from "@/lib/api/types";

export interface Category {
  id: number;
  name: string;
  slug: string;
  description: string;
  created_at: string;
  updated_at: string;
}

export interface CategoriesList {
  items: Category[];
  page: number;
  page_size: number;
  total: number;
}

export interface CreateCategoryInput {
  name: string;
  description: string;
}

export interface UpdateCategoryInput {
  name: string;
  description: string;
}

export async function getCategories(page = 1, pageSize = 20) {
  const query = new URLSearchParams({
    page: String(page),
    pageSize: String(pageSize),
  });

  return apiClient.get<APIResponseEnvelope<CategoriesList>>(
    `/api/v1/categories?${query.toString()}`
  );
}

export async function getCategoryById(id: number) {
  return apiClient.get<APIResponseEnvelope<Category>>(`/api/v1/categories/${id}`);
}

export async function createCategory(input: CreateCategoryInput, token: string) {
  return apiClient.post<APIResponseEnvelope<Category>, CreateCategoryInput>(
    "/api/v1/admin/categories",
    input,
    { token }
  );
}

export async function updateCategory(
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

export async function deleteCategory(id: number, token: string) {
  return apiClient.delete<APIResponseEnvelope<{ id: number }>>(
    `/api/v1/admin/categories/${id}`,
    { token }
  );
}
