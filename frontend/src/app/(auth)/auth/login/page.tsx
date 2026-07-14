import Link from "next/link";

import { LoginForm } from "@/components/forms/login-form";
import { PageContainer } from "@/components/layout/page-container";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";

export default function LoginPage() {
  return (
    <PageContainer className="flex min-h-screen items-center justify-center py-16">
      <Card className="w-full max-w-md">
        <CardHeader>
          <CardTitle>Login</CardTitle>
          <CardDescription>Sign in to access your role dashboard.</CardDescription>
        </CardHeader>
        <CardContent className="space-y-4">
          <LoginForm />
          <div className="rounded-md border bg-muted/40 p-3 text-xs">
            <p className="font-medium">Demo accounts</p>
            <p>Admin: admin@tradieconnect.local / Admin@12345</p>
            <p>Customer: customer@tradieconnect.local / Customer@12345</p>
            <p>Tradie: tradie@tradieconnect.local / Tradie@12345</p>
          </div>
          <p className="text-sm text-muted-foreground">
            No account yet? <Link href="/auth/register" className="underline">Register</Link>
          </p>
        </CardContent>
      </Card>
    </PageContainer>
  );
}
