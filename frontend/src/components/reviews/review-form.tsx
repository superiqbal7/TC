"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { Controller, useForm } from "react-hook-form";
import { z } from "zod";

import { FormField } from "@/components/forms/form-field";
import { StarRatingInput } from "@/components/reviews/star-rating-input";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import type { CreateReviewInput } from "@/lib/api/reviews";

const reviewSchema = z.object({
  rating: z.number().min(1, "Select a rating.").max(5, "Rating must be 5 or less."),
  title: z.string().trim().max(120, "Title must be 120 characters or fewer."),
  comment: z
    .string()
    .trim()
    .min(10, "Comment must be at least 10 characters.")
    .max(2000, "Comment must be 2000 characters or fewer."),
});

type ReviewFormValues = z.infer<typeof reviewSchema>;

interface ReviewFormProps {
  jobID: string;
  isSubmitting: boolean;
  onSubmit: (payload: CreateReviewInput) => Promise<void>;
}

export function ReviewForm({ jobID, isSubmitting, onSubmit }: ReviewFormProps) {
  const {
    control,
    register,
    handleSubmit,
    formState: { errors },
  } = useForm<ReviewFormValues>({
    resolver: zodResolver(reviewSchema),
    defaultValues: {
      rating: 0,
      title: "",
      comment: "",
    },
  });

  const submit = async (values: ReviewFormValues) => {
    await onSubmit({
      job_id: jobID,
      rating: values.rating,
      title: values.title.trim(),
      comment: values.comment.trim(),
    });
  };

  return (
    <form className="space-y-4" onSubmit={handleSubmit(submit)} noValidate>
      <FormField label="Rating" htmlFor="review-rating" error={errors.rating?.message}>
        <Controller
          control={control}
          name="rating"
          render={({ field }) => (
            <div id="review-rating">
              <StarRatingInput
                value={field.value}
                onChange={field.onChange}
                disabled={isSubmitting}
              />
            </div>
          )}
        />
      </FormField>

      <FormField
        label="Title"
        htmlFor="review-title"
        hint="Optional short headline for your review"
        error={errors.title?.message}
      >
        <Input id="review-title" {...register("title")} />
      </FormField>

      <FormField
        label="Comment"
        htmlFor="review-comment"
        error={errors.comment?.message}
      >
        <textarea
          id="review-comment"
          rows={4}
          className="w-full rounded-md border border-input bg-background px-3 py-2 text-sm outline-none focus-visible:border-ring focus-visible:ring-[3px] focus-visible:ring-ring/50"
          {...register("comment")}
        />
      </FormField>

      <Button type="submit" disabled={isSubmitting}>
        {isSubmitting ? "Submitting review..." : "Submit review"}
      </Button>
    </form>
  );
}
