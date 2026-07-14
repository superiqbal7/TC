import { type ReactNode } from "react";

import { RequireAuth } from "@/components/auth/require-auth";
import { DashboardLayout } from "@/components/layout/dashboard-layout";

const tradieSidebarItems = [
  { label: "Dashboard", href: "/tradie/dashboard" },
  { label: "Profile", href: "/tradie/profile" },
  { label: "Leads", href: "/tradie/leads" },
];

interface TradieLayoutProps {
  children: ReactNode;
}

export default function TradieLayout({ children }: TradieLayoutProps) {
  return (
    <RequireAuth allowedRoles={["tradie"]}>
      <DashboardLayout roleTitle="Tradie" sidebarItems={tradieSidebarItems}>
        {children}
      </DashboardLayout>
    </RequireAuth>
  );
}
