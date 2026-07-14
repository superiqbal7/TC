"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { useForm } from "react-hook-form";
import { z } from "zod";

import { FormField } from "@/components/forms/form-field";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import type { Category } from "@/lib/api/categories";
import type {
  CreateJobInput,
  Job,
  JobPropertyType,
  JobStatus,
  JobUrgency,
  UpdateJobInput,
} from "@/lib/api/jobs";

const jobFormSchema = z
  .object({
    title: z
      .string()
      .trim()
      .min(1, "Title is required.")
      .max(160, "Title must be 160 characters or fewer."),
    description: z
      .string()
      .trim()
      .min(1, "Description is required.")
      .max(4000, "Description must be 4000 characters or fewer."),
    category_id: z.string().trim().min(1, "Category is required."),
    urgency: z.enum(["urgent", "within_week", "flexible"]),
    preferred_time: z.string().trim().max(255, "Preferred time must be 255 characters or fewer."),
    suburb: z
      .string()
      .trim()
      .min(1, "Suburb is required.")
      .max(120, "Suburb must be 120 characters or fewer."),
    postcode: z
      .string()
      .trim()
      .min(1, "Postcode is required.")
      .max(12, "Postcode must be 12 characters or fewer."),
    budget_min: z.string().optional(),
    budget_max: z.string().optional(),
    property_type: z.enum(["house", "apartment", "commercial", "other"]),
    status: z.enum(["open", "cancelled", "completed"]).optional(),
  })
  .superRefine((values, ctx) => {
    const budgetMin =
      values.budget_min && values.budget_min.trim() !== ""
        ? Number(values.budget_min)
        : undefined;
    const budgetMax =
      values.budget_max && values.budget_max.trim() !== ""
        ? Number(values.budget_max)
        : undefined;

    if (budgetMin !== undefined && (Number.isNaN(budgetMin) || budgetMin < 0)) {
      ctx.addIssue({
        code: z.ZodIssueCode.custom,
        path: ["budget_min"],
        message: "Must be greater than or equal to 0.",
      });
    }
    if (budgetMax !== undefined && (Number.isNaN(budgetMax) || budgetMax < 0)) {
      ctx.addIssue({
        code: z.ZodIssueCode.custom,
        path: ["budget_max"],
        message: "Must be greater than or equal to 0.",
      });
    }

    if (
      budgetMin !== undefined &&
      budgetMax !== undefined &&
      !Number.isNaN(budgetMin) &&
      !Number.isNaN(budgetMax) &&
      budgetMax < budgetMin
    ) {
      ctx.addIssue({
        code: z.ZodIssueCode.custom,
        path: ["budget_max"],
        message: "Budget max should not be less than budget min.",
      });
    }
  });

type JobFormValues = z.infer<typeof jobFormSchema>;

export interface JobFormSubmitPayload extends CreateJobInput {
  status?: JobStatus;
}

interface JobFormProps {
  categories: Category[];
  initialJob: Job | null;
  isSubmitting: boolean;
  includeStatusField?: boolean;
  submitLabel: string;
  onSubmit: (values: JobFormSubmitPayload) => Promise<void>;
}

export function JobForm({
  categories,
  initialJob,
  isSubmitting,
  includeStatusField = false,
  submitLabel,
  onSubmit,
}: JobFormProps) {
  const {
    register,
    handleSubmit,
    formState: { errors },
  } = useForm<JobFormValues>({
    resolver: zodResolver(jobFormSchema),
    values: {
      title: initialJob?.title ?? "",
      description: initialJob?.description ?? "",
      category_id:
        initialJob?.category_id !== undefined && initialJob?.category_id !== null
          ? String(initialJob.category_id)
          : "",
      urgency: (initialJob?.urgency ?? "within_week") as JobUrgency,
      preferred_time: initialJob?.preferred_time ?? "",
      suburb: initialJob?.suburb ?? "",
      postcode: initialJob?.postcode ?? "",
      budget_min:
        initialJob?.budget_min !== null && initialJob?.budget_min !== undefined
          ? String(initialJob.budget_min)
          : "",
      budget_max:
        initialJob?.budget_max !== null && initialJob?.budget_max !== undefined
          ? String(initialJob.budget_max)
          : "",
      property_type: (initialJob?.property_type ?? "house") as JobPropertyType,
      status: (initialJob?.status ?? "open") as JobStatus,
    },
  });

  const submit = async (values: JobFormValues) => {
    const payload: JobFormSubmitPayload = {
      title: values.title,
      description: values.description,
      category_id: Number(values.category_id),
      urgency: values.urgency,
      preferred_time: values.preferred_time,
      suburb: values.suburb,
      postcode: values.postcode,
      budget_min:
        values.budget_min && values.budget_min.trim() !== ""
          ? Number(values.budget_min)
          : undefined,
      budget_max:
        values.budget_max && values.budget_max.trim() !== ""
          ? Number(values.budget_max)
          : undefined,
      property_type: values.property_type,
    };

    if (includeStatusField && values.status) {
      (payload as UpdateJobInput).status = values.status;
    }

    await onSubmit(payload);
  };

  return (
    <form className="space-y-4" onSubmit={handleSubmit(submit)} noValidate>
      <FormField label="Title" htmlFor="job-title" error={errors.title?.message}>
        <Input id="job-title" {...register("title")} />
      </FormField>

      <FormField
        label="Description"
        htmlFor="job-description"
        error={errors.description?.message}
      >
        <textarea
          id="job-description"
          rows={4}
          className="w-full rounded-md border border-input bg-background px-3 py-2 text-sm shadow-xs transition-[color,box-shadow] outline-none focus-visible:border-ring focus-visible:ring-[3px] focus-visible:ring-ring/50"
          {...register("description")}
        />
      </FormField>

      <div className="grid gap-4 sm:grid-cols-2">
        <FormField label="Category" htmlFor="job-category" error={errors.category_id?.message}>
          <select
            id="job-category"
            className="flex h-9 w-full rounded-md border border-input bg-background px-3 py-1 text-sm shadow-xs transition-[color,box-shadow] outline-none focus-visible:border-ring focus-visible:ring-[3px] focus-visible:ring-ring/50"
            {...register("category_id")}
          >
            <option value="">Select category</option>
            {categories.map((category) => (
              <option key={category.id} value={category.id}>
                {category.name}
              </option>
            ))}
          </select>
        </FormField>

        <FormField label="Urgency" htmlFor="job-urgency" error={errors.urgency?.message}>
          <select
            id="job-urgency"
            className="flex h-9 w-full rounded-md border border-input bg-background px-3 py-1 text-sm shadow-xs transition-[color,box-shadow] outline-none focus-visible:border-ring focus-visible:ring-[3px] focus-visible:ring-ring/50"
            {...register("urgency")}
          >
            <option value="urgent">Urgent</option>
            <option value="within_week">Within week</option>
            <option value="flexible">Flexible</option>
          </select>
        </FormField>
      </div>

      <div className="grid gap-4 sm:grid-cols-2">
        <FormField
          label="Preferred Time"
          htmlFor="job-preferred-time"
          error={errors.preferred_time?.message}
        >
          <Input id="job-preferred-time" {...register("preferred_time")} />
        </FormField>

        <FormField
          label="Property Type"
          htmlFor="job-property-type"
          error={errors.property_type?.message}
        >
          <select
            id="job-property-type"
            className="flex h-9 w-full rounded-md border border-input bg-background px-3 py-1 text-sm shadow-xs transition-[color,box-shadow] outline-none focus-visible:border-ring focus-visible:ring-[3px] focus-visible:ring-ring/50"
            {...register("property_type")}
          >
            <option value="house">House</option>
            <option value="apartment">Apartment</option>
            <option value="commercial">Commercial</option>
            <option value="other">Other</option>
          </select>
        </FormField>
      </div>

      <div className="grid gap-4 sm:grid-cols-2">
        <FormField label="Suburb" htmlFor="job-suburb" error={errors.suburb?.message}>
          <Input id="job-suburb" {...register("suburb")} />
        </FormField>

        <FormField label="Postcode" htmlFor="job-postcode" error={errors.postcode?.message}>
          <Input id="job-postcode" {...register("postcode")} />
        </FormField>
      </div>

      <div className="grid gap-4 sm:grid-cols-2">
        <FormField
          label="Budget Min"
          htmlFor="job-budget-min"
          error={errors.budget_min?.message}
        >
          <Input id="job-budget-min" type="number" min="0" step="0.01" {...register("budget_min")} />
        </FormField>

        <FormField
          label="Budget Max"
          htmlFor="job-budget-max"
          error={errors.budget_max?.message}
        >
          <Input id="job-budget-max" type="number" min="0" step="0.01" {...register("budget_max")} />
        </FormField>
      </div>

      {includeStatusField ? (
        <FormField label="Status" htmlFor="job-status" error={errors.status?.message}>
          <select
            id="job-status"
            className="flex h-9 w-full rounded-md border border-input bg-background px-3 py-1 text-sm shadow-xs transition-[color,box-shadow] outline-none focus-visible:border-ring focus-visible:ring-[3px] focus-visible:ring-ring/50"
            {...register("status")}
          >
            <option value="open">Open</option>
            <option value="cancelled">Cancelled</option>
            <option value="completed">Completed</option>
          </select>
        </FormField>
      ) : null}

      <Button type="submit" disabled={isSubmitting}>
        {isSubmitting ? "Saving..." : submitLabel}
      </Button>
    </form>
  );
}
