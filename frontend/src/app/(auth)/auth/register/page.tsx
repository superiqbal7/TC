import Link from "next/link";

import { RegisterForm } from "@/components/forms/register-form";
import { PageContainer } from "@/components/layout/page-container";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";

export default function RegisterPage() {
  return (
    <PageContainer className="flex min-h-screen items-center justify-center py-16">
      <Card className="w-full max-w-md">
        <CardHeader>
          <CardTitle>Register</CardTitle>
          <CardDescription>Create a customer or tradie account.</CardDescription>
        </CardHeader>
        <CardContent className="space-y-4">
          <RegisterForm />
          <p className="text-sm text-muted-foreground">
            Already have an account? <Link href="/auth/login" className="underline">Login</Link>
          </p>
        </CardContent>
      </Card>
    </PageContainer>
  );
}
