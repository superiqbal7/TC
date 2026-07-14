"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { useRouter } from "next/navigation";
import { useState } from "react";
import { useForm } from "react-hook-form";
import { z } from "zod";

import { FormField } from "@/components/forms/form-field";
import { InlineFormError } from "@/components/feedback/error-message";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { useAuth } from "@/hooks/use-auth";
import { APIClientError } from "@/lib/api/client";
import type { UserRole } from "@/lib/auth/types";

const registerSchema = z
  .object({
    email: z
      .string()
      .trim()
      .email("Enter a valid email address.")
      .max(320, "Email must be 320 characters or fewer."),
    password: z
      .string()
      .min(8, "Password must be at least 8 characters.")
      .max(128, "Password must be 128 characters or fewer."),
    confirmPassword: z.string().min(8, "Confirm your password."),
    role: z.enum(["customer", "tradie"]),
  })
  .refine((values) => values.password === values.confirmPassword, {
    message: "Passwords do not match.",
    path: ["confirmPassword"],
  });

type RegisterFormValues = z.infer<typeof registerSchema>;

export function RegisterForm() {
  const { register: registerAccount } = useAuth();
  const router = useRouter();
  const [submitError, setSubmitError] = useState<string | null>(null);

  const {
    register,
    handleSubmit,
    formState: { errors, isSubmitting },
  } = useForm<RegisterFormValues>({
    resolver: zodResolver(registerSchema),
    defaultValues: {
      email: "",
      password: "",
      confirmPassword: "",
      role: "customer",
    },
  });

  const onSubmit = async (values: RegisterFormValues) => {
    setSubmitError(null);

    try {
      const session = await registerAccount({
        email: values.email,
        password: values.password,
        role: values.role,
      });
      router.push(defaultDashboardPath(session.role));
    } catch (error) {
      if (error instanceof APIClientError) {
        setSubmitError(error.message);
        return;
      }

      setSubmitError("Registration failed. Please try again.");
    }
  };

  return (
    <form className="space-y-4" onSubmit={handleSubmit(onSubmit)} noValidate>
      <FormField
        label="Email"
        htmlFor="register-email"
        error={errors.email?.message}
      >
        <Input id="register-email" type="email" autoComplete="email" {...register("email")} />
      </FormField>

      <FormField
        label="Password"
        htmlFor="register-password"
        error={errors.password?.message}
      >
        <Input
          id="register-password"
          type="password"
          autoComplete="new-password"
          {...register("password")}
        />
      </FormField>

      <FormField
        label="Confirm password"
        htmlFor="register-confirm-password"
        error={errors.confirmPassword?.message}
      >
        <Input
          id="register-confirm-password"
          type="password"
          autoComplete="new-password"
          {...register("confirmPassword")}
        />
      </FormField>

      <FormField label="Account type" htmlFor="register-role" error={errors.role?.message}>
        <select
          id="register-role"
          className="flex h-9 w-full rounded-md border border-input bg-background px-3 py-1 text-sm shadow-xs transition-[color,box-shadow] outline-none focus-visible:border-ring focus-visible:ring-[3px] focus-visible:ring-ring/50"
          {...register("role")}
        >
          <option value="customer">Customer</option>
          <option value="tradie">Tradie</option>
        </select>
      </FormField>

      <InlineFormError message={submitError} />

      <Button type="submit" className="w-full" disabled={isSubmitting}>
        {isSubmitting ? "Creating account..." : "Create account"}
      </Button>
    </form>
  );
}

function defaultDashboardPath(role: UserRole) {
  switch (role) {
    case "customer":
      return "/customer/dashboard";
    case "tradie":
      return "/tradie/dashboard";
    case "admin":
      return "/admin/dashboard";
    default:
      return "/";
  }
}
