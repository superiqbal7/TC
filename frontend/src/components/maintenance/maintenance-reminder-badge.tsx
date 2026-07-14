import type { MaintenanceTaskStatus } from "@/lib/api/maintenance";
import { cn } from "@/lib/utils";

interface MaintenanceReminderBadgeProps {
  status: MaintenanceTaskStatus;
}

const statusStyle: Record<MaintenanceTaskStatus, string> = {
  completed:
    "border-emerald-300 bg-emerald-500/10 text-emerald-700 dark:border-emerald-500/40 dark:text-emerald-300",
  upcoming:
    "border-blue-300 bg-blue-500/10 text-blue-700 dark:border-blue-500/40 dark:text-blue-300",
  overdue:
    "border-rose-300 bg-rose-500/10 text-rose-700 dark:border-rose-500/40 dark:text-rose-300",
};

const statusLabel: Record<MaintenanceTaskStatus, string> = {
  completed: "Completed",
  upcoming: "Upcoming",
  overdue: "Overdue",
};

export function MaintenanceReminderBadge({ status }: MaintenanceReminderBadgeProps) {
  return (
    <span
      className={cn(
        "inline-flex items-center rounded-full border px-2.5 py-1 text-xs font-semibold",
        statusStyle[status]
      )}
    >
      {statusLabel[status]}
    </span>
  );
}
