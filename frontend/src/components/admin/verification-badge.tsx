import { cn } from "@/lib/utils";

interface VerificationBadgeProps {
  status: "pending" | "verified" | "rejected" | string;
}

export function VerificationBadge({ status }: VerificationBadgeProps) {
  return (
    <span
      className={cn(
        "inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium",
        status === "verified" && "bg-emerald-100 text-emerald-700",
        status === "pending" && "bg-amber-100 text-amber-700",
        status === "rejected" && "bg-rose-100 text-rose-700",
        status !== "verified" && status !== "pending" && status !== "rejected" && "bg-muted text-muted-foreground"
      )}
    >
      {status}
    </span>
  );
}
