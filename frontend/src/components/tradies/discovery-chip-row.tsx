import { Flame, ShieldCheck, Siren, TrendingUp } from "lucide-react";
import type { ComponentType } from "react";

interface DiscoveryChip {
  key: string;
  label: string;
  icon: ComponentType<{ className?: string }>;
}

const chips: DiscoveryChip[] = [
  { key: "popular", label: "Popular in your area", icon: TrendingUp },
  { key: "emergency", label: "Emergency jobs", icon: Siren },
  { key: "high-demand", label: "High demand", icon: Flame },
  { key: "verified", label: "Verified tradies", icon: ShieldCheck },
];

export function DiscoveryChipRow() {
  return (
    <div className="flex flex-wrap gap-2">
      {chips.map((chip) => {
        const Icon = chip.icon;
        return (
          <span
            key={chip.key}
            className="inline-flex items-center gap-1.5 rounded-full border border-border/90 bg-card px-3 py-1.5 text-xs font-semibold text-muted-foreground shadow-[var(--soft-shadow)]"
          >
            <Icon className="size-3.5 text-primary" />
            {chip.label}
          </span>
        );
      })}
    </div>
  );
}
