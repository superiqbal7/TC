"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { useCallback, useEffect, useMemo, useState } from "react";
import { useForm } from "react-hook-form";
import { z } from "zod";

import { EmptyStateCard } from "@/components/feedback/empty-state-card";
import { ErrorMessage } from "@/components/feedback/error-message";
import { CardSkeleton, PageLoadingIndicator } from "@/components/feedback/loading-skeleton";
import { FormField } from "@/components/forms/form-field";
import { PageHeader } from "@/components/layout/page-header";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { useAuth } from "@/hooks/use-auth";
import {
  createAdminCategory,
  deleteAdminCategory,
  getAdminCategories,
  updateAdminCategory,
  type Category,
} from "@/lib/api/admin";
import { APIClientError } from "@/lib/api/client";

const categoryFormSchema = z.object({
  name: z.string().min(2, "Name must be at least 2 characters."),
  description: z.string().max(500, "Description must be 500 characters or fewer."),
});

type CategoryFormValues = z.infer<typeof categoryFormSchema>;

export default function AdminCategoriesPage() {
  const { session } = useAuth();
  const token = session?.token;

  const [categories, setCategories] = useState<Category[]>([]);
  const [isLoading, setIsLoading] = useState(true);
  const [isDeletingId, setIsDeletingId] = useState<number | null>(null);
  const [selectedCategory, setSelectedCategory] = useState<Category | null>(null);
  const [apiError, setAPIError] = useState<string | null>(null);

  const {
    register,
    handleSubmit,
    reset,
    formState: { errors, isSubmitting },
  } = useForm<CategoryFormValues>({
    resolver: zodResolver(categoryFormSchema),
    defaultValues: {
      name: "",
      description: "",
    },
  });

  const isEditMode = Boolean(selectedCategory);

  const loadCategories = useCallback(async () => {
    if (!token) {
      return;
    }
    const authToken = token;

    setIsLoading(true);
    setAPIError(null);

    try {
      const response = await getAdminCategories(authToken, 1, 100);
      setCategories(response.data.items);
    } catch (error) {
      if (error instanceof APIClientError) {
        setAPIError(error.message);
      } else {
        setAPIError("Failed to load categories.");
      }
    } finally {
      setIsLoading(false);
    }
  }, [token]);

  useEffect(() => {
    loadCategories();
  }, [loadCategories]);

  useEffect(() => {
    if (!selectedCategory) {
      reset({ name: "", description: "" });
      return;
    }

    reset({
      name: selectedCategory.name,
      description: selectedCategory.description,
    });
  }, [reset, selectedCategory]);

  const onSubmit = async (values: CategoryFormValues) => {
    if (!token) {
      setAPIError("You must be logged in to manage categories.");
      return;
    }

    setAPIError(null);

    try {
      if (selectedCategory) {
        await updateAdminCategory(selectedCategory.id, values, token);
      } else {
        await createAdminCategory(values, token);
      }

      setSelectedCategory(null);
      reset({ name: "", description: "" });
      await loadCategories();
    } catch (error) {
      if (error instanceof APIClientError) {
        setAPIError(error.message);
      } else {
        setAPIError("Failed to save category.");
      }
    }
  };

  const onDelete = async (id: number) => {
    if (!token) {
      setAPIError("You must be logged in to manage categories.");
      return;
    }

    setAPIError(null);
    setIsDeletingId(id);

    try {
      await deleteAdminCategory(id, token);
      if (selectedCategory?.id === id) {
        setSelectedCategory(null);
        reset({ name: "", description: "" });
      }
      await loadCategories();
    } catch (error) {
      if (error instanceof APIClientError) {
        setAPIError(error.message);
      } else {
        setAPIError("Failed to delete category.");
      }
    } finally {
      setIsDeletingId(null);
    }
  };

  const formTitle = useMemo(() => {
    return isEditMode ? "Edit Category" : "Create Category";
  }, [isEditMode]);

  return (
    <div className="space-y-6">
      <PageHeader
        title="Category Management"
        description="Create, update, and remove service categories."
      />

      {apiError ? <ErrorMessage message={apiError} onRetry={loadCategories} /> : null}

      <Card>
        <CardHeader>
          <CardTitle>{formTitle}</CardTitle>
        </CardHeader>
        <CardContent>
          <form className="space-y-4" onSubmit={handleSubmit(onSubmit)} noValidate>
            <FormField label="Name" htmlFor="category-name" error={errors.name?.message}>
              <input
                id="category-name"
                className="flex h-9 w-full rounded-md border border-input bg-background px-3 py-1 text-sm shadow-xs transition-[color,box-shadow] outline-none focus-visible:border-ring focus-visible:ring-[3px] focus-visible:ring-ring/50"
                {...register("name")}
              />
            </FormField>

            <FormField
              label="Description"
              htmlFor="category-description"
              error={errors.description?.message}
            >
              <textarea
                id="category-description"
                rows={3}
                className="w-full rounded-md border border-input bg-background px-3 py-2 text-sm shadow-xs transition-[color,box-shadow] outline-none focus-visible:border-ring focus-visible:ring-[3px] focus-visible:ring-ring/50"
                {...register("description")}
              />
            </FormField>

            <div className="flex gap-2">
              <Button type="submit" disabled={isSubmitting}>
                {isSubmitting
                  ? isEditMode
                    ? "Saving..."
                    : "Creating..."
                  : isEditMode
                    ? "Save changes"
                    : "Create category"}
              </Button>

              {isEditMode ? (
                <Button
                  type="button"
                  variant="outline"
                  onClick={() => setSelectedCategory(null)}
                >
                  Cancel
                </Button>
              ) : null}
            </div>
          </form>
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle>Existing Categories</CardTitle>
        </CardHeader>
        <CardContent className="space-y-3">
          {isLoading ? (
            <>
              <PageLoadingIndicator label="Loading categories..." />
              <div className="space-y-3">
                {Array.from({ length: 3 }).map((_, index) => (
                  <CardSkeleton key={index} lines={2} />
                ))}
              </div>
            </>
          ) : null}

          {!isLoading && categories.length === 0 ? (
            <EmptyStateCard
              title="No categories found"
              description="Create your first category to make it available for tradie onboarding and customer jobs."
            />
          ) : null}

          {categories.map((category) => (
            <div
              key={category.id}
              className="rounded-md border border-border bg-background p-4"
            >
              <div className="flex flex-wrap items-start justify-between gap-3">
                <div>
                  <p className="font-medium">{category.name}</p>
                  <p className="text-xs text-muted-foreground">Slug: {category.slug}</p>
                  <p className="mt-1 text-sm text-muted-foreground">
                    {category.description || "No description"}
                  </p>
                </div>

                <div className="flex gap-2">
                  <Button
                    variant="outline"
                    type="button"
                    onClick={() => setSelectedCategory(category)}
                  >
                    Edit
                  </Button>
                  <Button
                    variant="outline"
                    type="button"
                    onClick={() => onDelete(category.id)}
                    disabled={isDeletingId === category.id}
                  >
                    {isDeletingId === category.id ? "Deleting..." : "Delete"}
                  </Button>
                </div>
              </div>
            </div>
          ))}
        </CardContent>
      </Card>
    </div>
  );
}
