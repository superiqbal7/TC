import { MaintenanceTaskCard } from "@/components/maintenance/maintenance-task-card";
import type { MaintenanceTask } from "@/lib/api/maintenance";

interface MaintenanceTimelineProps {
  tasks: MaintenanceTask[];
  onCompleteTask: (taskID: string) => void;
  completingTaskID: string | null;
}

export function MaintenanceTimeline({
  tasks,
  onCompleteTask,
  completingTaskID,
}: MaintenanceTimelineProps) {
  const grouped = groupByMonth(tasks);

  if (grouped.length === 0) {
    return (
      <div className="rounded-xl border border-dashed border-border p-6 text-sm text-muted-foreground">
        No maintenance tasks yet. Generate your maintenance plan to see timeline items.
      </div>
    );
  }

  return (
    <div className="space-y-6">
      {grouped.map((group) => (
        <section key={group.label} className="space-y-3">
          <header className="flex items-center justify-between">
            <h3 className="text-lg font-semibold text-foreground">{group.label}</h3>
            <p className="text-xs text-muted-foreground">
              {group.tasks.length} task{group.tasks.length === 1 ? "" : "s"}
            </p>
          </header>
          <div className="grid gap-3 md:grid-cols-2">
            {group.tasks.map((task) => (
              <MaintenanceTaskCard
                key={task.id}
                task={task}
                onComplete={onCompleteTask}
                isCompleting={completingTaskID === task.id}
              />
            ))}
          </div>
        </section>
      ))}
    </div>
  );
}

function groupByMonth(tasks: MaintenanceTask[]) {
  const map = new Map<string, MaintenanceTask[]>();
  for (const task of tasks) {
    const dueDate = new Date(task.next_due_at);
    const key = dueDate.toLocaleDateString(undefined, {
      month: "long",
      year: "numeric",
    });
    const list = map.get(key) ?? [];
    list.push(task);
    map.set(key, list);
  }

  const groups = Array.from(map.entries()).map(([label, groupTasks]) => ({
    label,
    tasks: [...groupTasks].sort(
      (a, b) =>
        new Date(a.next_due_at).getTime() - new Date(b.next_due_at).getTime()
    ),
  }));

  groups.sort((a, b) => {
    const aTime = new Date(a.tasks[0]?.next_due_at ?? 0).getTime();
    const bTime = new Date(b.tasks[0]?.next_due_at ?? 0).getTime();
    return aTime - bTime;
  });

  return groups;
}
