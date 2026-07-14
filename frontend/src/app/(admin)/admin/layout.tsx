import { type ReactNode } from "react";

import { RequireAuth } from "@/components/auth/require-auth";
import { DashboardLayout } from "@/components/layout/dashboard-layout";

const adminSidebarItems = [
  { label: "Dashboard", href: "/admin/dashboard" },
  { label: "Users", href: "/admin/users" },
  { label: "Tradies", href: "/admin/tradies" },
  { label: "Jobs", href: "/admin/jobs" },
  { label: "Reviews", href: "/admin/reviews" },
  { label: "Categories", href: "/admin/categories" },
  { label: "Feature Flags", href: "/admin/feature-flags" },
];

interface AdminLayoutProps {
  children: ReactNode;
}

export default function AdminLayout({ children }: AdminLayoutProps) {
  return (
    <RequireAuth allowedRoles={["admin"]}>
      <DashboardLayout roleTitle="Admin" sidebarItems={adminSidebarItems}>
        {children}
      </DashboardLayout>
    </RequireAuth>
  );
}
