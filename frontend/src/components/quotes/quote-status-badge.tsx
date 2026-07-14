import { cn } from "@/lib/utils";
import type { QuoteStatus } from "@/lib/api/quotes";

interface QuoteStatusBadgeProps {
  status: QuoteStatus;
}

const statusStyles: Record<QuoteStatus, string> = {
  submitted: "border-blue-300 bg-blue-50 text-blue-700",
  accepted: "border-emerald-300 bg-emerald-50 text-emerald-700",
  rejected: "border-zinc-300 bg-zinc-100 text-zinc-700",
  withdrawn: "border-amber-300 bg-amber-50 text-amber-700",
};

export function QuoteStatusBadge({ status }: QuoteStatusBadgeProps) {
  return (
    <span
      className={cn(
        "inline-flex rounded-full border px-2.5 py-1 text-xs font-medium capitalize",
        statusStyles[status]
      )}
    >
      {status}
    </span>
  );
}
