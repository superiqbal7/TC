import { type ReactNode } from "react";

import { RequireAuth } from "@/components/auth/require-auth";
import { DashboardLayout } from "@/components/layout/dashboard-layout";

const customerSidebarItems = [
  { label: "Dashboard", href: "/customer/dashboard" },
  { label: "Profile", href: "/customer/profile" },
  { label: "Jobs & Quotes", href: "/customer/jobs" },
  { label: "Home Maintenance", href: "/customer/home-maintenance" },
];

interface CustomerLayoutProps {
  children: ReactNode;
}

export default function CustomerLayout({ children }: CustomerLayoutProps) {
  return (
    <RequireAuth allowedRoles={["customer"]}>
      <DashboardLayout roleTitle="Customer" sidebarItems={customerSidebarItems}>
        {children}
      </DashboardLayout>
    </RequireAuth>
  );
}
