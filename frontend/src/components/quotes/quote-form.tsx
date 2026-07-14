"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { useForm } from "react-hook-form";
import { z } from "zod";

import { FormField } from "@/components/forms/form-field";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import type { SubmitQuoteInput } from "@/lib/api/quotes";

const quoteSchema = z.object({
  amount: z
    .string()
    .trim()
    .min(1, "Amount is required.")
    .refine((value) => Number(value) > 0, "Amount must be greater than 0.")
    .transform((value) => Number(value)),
  estimated_timeline: z
    .string()
    .trim()
    .min(1, "Estimated timeline is required.")
    .max(255, "Estimated timeline must be 255 characters or fewer."),
  message: z
    .string()
    .trim()
    .max(2000, "Message must be 2000 characters or fewer.")
    .optional(),
});

type QuoteFormValues = z.infer<typeof quoteSchema>;
type QuoteFormInputValues = z.input<typeof quoteSchema>;

interface QuoteFormProps {
  onSubmit: (values: SubmitQuoteInput) => Promise<void>;
  isSubmitting: boolean;
}

export function QuoteForm({ onSubmit, isSubmitting }: QuoteFormProps) {
  const {
    register,
    handleSubmit,
    formState: { errors },
  } = useForm<QuoteFormInputValues, unknown, QuoteFormValues>({
    resolver: zodResolver(quoteSchema),
    defaultValues: {
      amount: "",
      estimated_timeline: "",
      message: "",
    },
  });

  const submit = async (values: QuoteFormValues) => {
    await onSubmit({
      amount: values.amount,
      estimated_timeline: values.estimated_timeline,
      message: values.message?.trim() || "",
    });
  };

  return (
    <form className="space-y-4" onSubmit={handleSubmit(submit)} noValidate>
      <FormField label="Quote amount (AUD)" htmlFor="quote-amount" error={errors.amount?.message}>
        <Input
          id="quote-amount"
          type="number"
          step="0.01"
          min="0"
          {...register("amount")}
        />
      </FormField>

      <FormField
        label="Estimated timeline"
        htmlFor="quote-estimated-timeline"
        hint="Example: 2-3 days from acceptance"
        error={errors.estimated_timeline?.message}
      >
        <Input id="quote-estimated-timeline" {...register("estimated_timeline")} />
      </FormField>

      <FormField
        label="Message"
        htmlFor="quote-message"
        hint="Optional: add inclusions, assumptions, or scheduling notes."
        error={errors.message?.message}
      >
        <textarea
          id="quote-message"
          rows={4}
          className="w-full rounded-md border border-input bg-background px-3 py-2 text-sm outline-none focus-visible:border-ring focus-visible:ring-[3px] focus-visible:ring-ring/50"
          {...register("message")}
        />
      </FormField>

      <Button type="submit" disabled={isSubmitting}>
        {isSubmitting ? "Submitting quote..." : "Submit quote"}
      </Button>
    </form>
  );
}
