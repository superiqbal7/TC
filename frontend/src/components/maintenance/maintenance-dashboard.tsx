import { type ReactNode } from "react";

import { Home, Sparkles, Wrench } from "lucide-react";

import { MaintenanceTimeline } from "@/components/maintenance/maintenance-timeline";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import type { MaintenanceTask, PropertyProfile } from "@/lib/api/maintenance";

interface MaintenanceDashboardProps {
  property: PropertyProfile;
  tasks: MaintenanceTask[];
  onCompleteTask: (taskID: string) => void;
  completingTaskID: string | null;
}

export function MaintenanceDashboard({
  property,
  tasks,
  onCompleteTask,
  completingTaskID,
}: MaintenanceDashboardProps) {
  const completedCount = tasks.filter((task) => task.status === "completed").length;
  const overdueCount = tasks.filter((task) => task.status === "overdue").length;

  return (
    <div className="space-y-5">
      <Card className="border-primary/15 !bg-primary text-white" style={{ backgroundImage: "var(--panel-gradient)" }}>
        <CardContent className="space-y-2 p-5">
          <p className="text-xs font-semibold uppercase tracking-[0.14em] text-white/80">
            AI Maintenance Planner
          </p>
          <h2 className="text-2xl font-semibold tracking-tight">Your Home Maintenance Plan</h2>
          <p className="text-sm text-white/85">
            Property-aware maintenance timeline for the next 12 months. Recommendations are advisory
            and can be completed as you go.
          </p>
        </CardContent>
      </Card>

      <div className="grid gap-3 md:grid-cols-3">
        <InfoCard
          title="Property"
          value={`${property.property_type} · ${property.bedrooms} bed · ${property.bathrooms} bath`}
          subtitle={property.location}
          icon={<Home className="size-4 text-primary" />}
        />
        <InfoCard
          title="Completed tasks"
          value={String(completedCount)}
          subtitle="Current cycle completion count"
          icon={<Sparkles className="size-4 text-emerald-500" />}
        />
        <InfoCard
          title="Overdue tasks"
          value={String(overdueCount)}
          subtitle="Tasks due now or overdue"
          icon={<Wrench className="size-4 text-rose-500" />}
        />
      </div>

      <MaintenanceTimeline
        tasks={tasks}
        onCompleteTask={onCompleteTask}
        completingTaskID={completingTaskID}
      />
    </div>
  );
}

function InfoCard({
  title,
  value,
  subtitle,
  icon,
}: {
  title: string;
  value: string;
  subtitle: string;
  icon: ReactNode;
}) {
  return (
    <Card>
      <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
        <CardTitle className="text-sm font-semibold text-muted-foreground">{title}</CardTitle>
        {icon}
      </CardHeader>
      <CardContent className="space-y-1">
        <p className="text-xl font-semibold tracking-tight text-foreground">{value}</p>
        <p className="text-xs text-muted-foreground">{subtitle}</p>
      </CardContent>
    </Card>
  );
}
