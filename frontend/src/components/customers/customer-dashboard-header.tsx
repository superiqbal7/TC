import Link from "next/link";

import { PageHeader } from "@/components/layout/page-header";
import { buttonVariants } from "@/components/ui/button";

interface CustomerDashboardHeaderProps {
  hasProfile: boolean;
}

export function CustomerDashboardHeader({
  hasProfile,
}: CustomerDashboardHeaderProps) {
  return (
    <PageHeader
      title="Customer Dashboard"
      description="Track your profile, jobs, and quote activity in one place."
      actions={
        <Link href="/customer/profile" className={buttonVariants({})}>
          {hasProfile ? "Edit Profile" : "Create Profile"}
        </Link>
      }
    />
  );
}
