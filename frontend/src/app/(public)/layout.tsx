import { type ReactNode } from "react";

import { FloatingHelpWidget } from "@/components/marketing/floating-help-widget";
import { ModernFooter } from "@/components/marketing/modern-footer";
import { PremiumNavbar } from "@/components/navigation/premium-navbar";

interface PublicLayoutProps {
  children: ReactNode;
}

export default function PublicLayout({ children }: PublicLayoutProps) {
  return (
    <div className="flex min-h-screen flex-col bg-gradient-to-b from-background/70 via-background to-background">
      <PremiumNavbar />
      <main className="flex-1">{children}</main>
      <ModernFooter />
      <FloatingHelpWidget />
    </div>
  );
}
