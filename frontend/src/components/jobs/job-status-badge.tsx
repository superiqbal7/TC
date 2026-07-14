import { cn } from "@/lib/utils";
import type { JobStatus } from "@/lib/api/jobs";
import type { MatchStatus } from "@/lib/api/matching";

interface JobStatusBadgeProps {
  status: JobStatus | MatchStatus;
}

const statusStyles: Record<JobStatus | MatchStatus, string> = {
  open: "border-emerald-300 bg-emerald-50 text-emerald-700",
  cancelled: "border-rose-300 bg-rose-50 text-rose-700",
  completed: "border-slate-300 bg-slate-100 text-slate-700",
  suggested: "border-blue-300 bg-blue-50 text-blue-700",
  viewed: "border-indigo-300 bg-indigo-50 text-indigo-700",
  quoted: "border-violet-300 bg-violet-50 text-violet-700",
  rejected: "border-zinc-300 bg-zinc-100 text-zinc-700",
};

export function JobStatusBadge({ status }: JobStatusBadgeProps) {
  return (
    <span
      className={cn(
        "inline-flex rounded-full border px-2.5 py-1 text-xs font-medium capitalize",
        statusStyles[status]
      )}
    >
      {status.replace("_", " ")}
    </span>
  );
}
