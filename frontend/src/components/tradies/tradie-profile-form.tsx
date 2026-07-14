"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { Controller, useForm } from "react-hook-form";
import { z } from "zod";

import { CategorySelector } from "@/components/tradies/category-selector";
import { ServiceAreaSelector } from "@/components/tradies/service-area-selector";
import { FormField } from "@/components/forms/form-field";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import type { Category } from "@/lib/api/categories";
import type { TradieProfile, UpsertTradieProfileInput } from "@/lib/api/tradies";

const tradieProfileSchema = z.object({
  business_name: z
    .string()
    .trim()
    .min(2, "Business name must be at least 2 characters.")
    .max(150, "Business name must be 150 characters or fewer."),
  description: z.string().trim().max(1500, "Description must be 1500 characters or fewer."),
  phone: z.string().trim().max(30, "Phone must be 30 characters or fewer."),
  website: z.string().trim().max(255, "Website must be 255 characters or fewer."),
  category_ids: z.array(z.number()).min(1, "Select at least one category."),
  service_areas: z
    .array(
      z.object({
        city: z
          .string()
          .trim()
          .min(1, "City is required.")
          .max(120, "City must be 120 characters or fewer."),
        postcode: z
          .string()
          .trim()
          .min(1, "Postcode is required.")
          .max(12, "Postcode must be 12 characters or fewer."),
      })
    )
    .min(1, "Add at least one service area."),
});

type TradieProfileFormValues = z.infer<typeof tradieProfileSchema>;

interface TradieProfileFormProps {
  categories: Category[];
  initialProfile: TradieProfile | null;
  isSubmitting: boolean;
  onSubmit: (values: UpsertTradieProfileInput) => Promise<void>;
}

export function TradieProfileForm({
  categories,
  initialProfile,
  isSubmitting,
  onSubmit,
}: TradieProfileFormProps) {
  const {
    control,
    register,
    handleSubmit,
    formState: { errors },
  } = useForm<TradieProfileFormValues>({
    resolver: zodResolver(tradieProfileSchema),
    values: {
      business_name: initialProfile?.business_name ?? "",
      description: initialProfile?.description ?? "",
      phone: initialProfile?.phone ?? "",
      website: initialProfile?.website ?? "",
      category_ids: initialProfile?.categories.map((category) => category.id) ?? [],
      service_areas:
        initialProfile?.service_areas.map((area) => ({
          city: area.city,
          postcode: area.postcode,
        })) ?? [{ city: "", postcode: "" }],
    },
  });

  return (
    <form className="space-y-4" onSubmit={handleSubmit(onSubmit)} noValidate>
      <FormField
        label="Business Name"
        htmlFor="tradie-business-name"
        error={errors.business_name?.message}
      >
        <Input id="tradie-business-name" {...register("business_name")} />
      </FormField>

      <FormField
        label="Description"
        htmlFor="tradie-description"
        error={errors.description?.message}
      >
        <textarea
          id="tradie-description"
          rows={4}
          className="w-full rounded-md border border-input bg-background px-3 py-2 text-sm shadow-xs transition-[color,box-shadow] outline-none focus-visible:border-ring focus-visible:ring-[3px] focus-visible:ring-ring/50"
          {...register("description")}
        />
      </FormField>

      <div className="grid gap-4 sm:grid-cols-2">
        <FormField label="Phone" htmlFor="tradie-phone" error={errors.phone?.message}>
          <Input id="tradie-phone" {...register("phone")} />
        </FormField>

        <FormField label="Website" htmlFor="tradie-website" error={errors.website?.message}>
          <Input id="tradie-website" {...register("website")} />
        </FormField>
      </div>

      <Controller
        control={control}
        name="category_ids"
        render={({ field }) => (
          <CategorySelector
            options={categories}
            value={field.value}
            onChange={field.onChange}
            error={errors.category_ids?.message}
          />
        )}
      />

      <Controller
        control={control}
        name="service_areas"
        render={({ field }) => (
          <ServiceAreaSelector
            value={field.value}
            onChange={field.onChange}
            error={errors.service_areas?.message}
          />
        )}
      />

      <Button type="submit" disabled={isSubmitting}>
        {isSubmitting
          ? initialProfile
            ? "Saving..."
            : "Creating..."
          : initialProfile
            ? "Save profile"
            : "Create profile"}
      </Button>
    </form>
  );
}
