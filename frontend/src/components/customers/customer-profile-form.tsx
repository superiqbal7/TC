"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { useForm } from "react-hook-form";
import { z } from "zod";

import { FormField } from "@/components/forms/form-field";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import type {
  CustomerProfile,
  UpsertCustomerProfileInput,
} from "@/lib/api/customers";

const customerProfileSchema = z.object({
  first_name: z
    .string()
    .trim()
    .min(1, "First name is required.")
    .max(80, "First name must be 80 characters or fewer."),
  last_name: z
    .string()
    .trim()
    .min(1, "Last name is required.")
    .max(80, "Last name must be 80 characters or fewer."),
  phone: z.string().trim().max(30, "Phone must be 30 characters or fewer."),
  suburb: z.string().trim().max(120, "Suburb must be 120 characters or fewer."),
  postcode: z.string().trim().max(12, "Postcode must be 12 characters or fewer."),
});

type CustomerProfileFormValues = z.infer<typeof customerProfileSchema>;

interface CustomerProfileFormProps {
  initialProfile: CustomerProfile | null;
  isSubmitting: boolean;
  onSubmit: (values: UpsertCustomerProfileInput) => Promise<void>;
}

export function CustomerProfileForm({
  initialProfile,
  isSubmitting,
  onSubmit,
}: CustomerProfileFormProps) {
  const {
    register,
    handleSubmit,
    formState: { errors },
  } = useForm<CustomerProfileFormValues>({
    resolver: zodResolver(customerProfileSchema),
    values: {
      first_name: initialProfile?.first_name ?? "",
      last_name: initialProfile?.last_name ?? "",
      phone: initialProfile?.phone ?? "",
      suburb: initialProfile?.suburb ?? "",
      postcode: initialProfile?.postcode ?? "",
    },
  });

  return (
    <form className="space-y-4" onSubmit={handleSubmit(onSubmit)} noValidate>
      <div className="grid gap-4 sm:grid-cols-2">
        <FormField
          label="First Name"
          htmlFor="customer-first-name"
          error={errors.first_name?.message}
        >
          <Input id="customer-first-name" {...register("first_name")} />
        </FormField>

        <FormField
          label="Last Name"
          htmlFor="customer-last-name"
          error={errors.last_name?.message}
        >
          <Input id="customer-last-name" {...register("last_name")} />
        </FormField>
      </div>

      <div className="grid gap-4 sm:grid-cols-3">
        <FormField label="Phone" htmlFor="customer-phone" error={errors.phone?.message}>
          <Input id="customer-phone" {...register("phone")} />
        </FormField>

        <FormField label="Suburb" htmlFor="customer-suburb" error={errors.suburb?.message}>
          <Input id="customer-suburb" {...register("suburb")} />
        </FormField>

        <FormField
          label="Postcode"
          htmlFor="customer-postcode"
          error={errors.postcode?.message}
        >
          <Input id="customer-postcode" {...register("postcode")} />
        </FormField>
      </div>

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
