import Link from "next/link";

import { MaintenanceReminderBadge } from "@/components/maintenance/maintenance-reminder-badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import type { MaintenanceTask } from "@/lib/api/maintenance";

interface MaintenanceTaskCardProps {
  task: MaintenanceTask;
  onComplete?: (taskID: string) => void;
  isCompleting?: boolean;
}

export function MaintenanceTaskCard({
  task,
  onComplete,
  isCompleting = false,
}: MaintenanceTaskCardProps) {
  const nextDueLabel = new Date(task.next_due_at).toLocaleDateString();
  const completedLabel = task.last_completed_at
    ? new Date(task.last_completed_at).toLocaleDateString()
    : null;

  return (
    <Card className="border-border/80 bg-card/95">
      <CardHeader className="space-y-2 pb-3">
        <div className="flex items-center justify-between gap-2">
          <CardTitle className="text-base">{task.task_title}</CardTitle>
          <MaintenanceReminderBadge status={task.status} />
        </div>
      </CardHeader>
      <CardContent className="space-y-3">
        <p className="text-sm text-muted-foreground">{task.task_description}</p>
        <div className="grid gap-1 text-xs text-muted-foreground">
          <p>
            Next due: <span className="font-medium text-foreground">{nextDueLabel}</span>
          </p>
          <p>
            Recurs every{" "}
            <span className="font-medium text-foreground">
              {task.recommended_interval_months} month
              {task.recommended_interval_months === 1 ? "" : "s"}
            </span>
          </p>
          <p>
            Last completed:{" "}
            <span className="font-medium text-foreground">{completedLabel ?? "Not yet completed"}</span>
          </p>
        </div>

        <div className="flex flex-wrap gap-2">
          {onComplete ? (
            <Button
              type="button"
              size="sm"
              onClick={() => onComplete(task.id)}
              disabled={isCompleting}
            >
              {isCompleting ? "Updating..." : "Mark complete"}
            </Button>
          ) : null}
          {task.category_slug ? (
            <Link href={`/tradies?category=${encodeURIComponent(task.category_slug)}`}>
              <Button type="button" size="sm" variant="outline">
                Find tradies
              </Button>
            </Link>
          ) : null}
        </div>
      </CardContent>
    </Card>
  );
}
