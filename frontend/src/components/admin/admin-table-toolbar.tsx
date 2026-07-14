import type { ReactNode } from "react";

interface AdminTableToolbarProps {
  title: string;
  description?: string;
  controls?: ReactNode;
}

export function AdminTableToolbar({ title, description, controls }: AdminTableToolbarProps) {
  return (
    <div className="flex flex-wrap items-start justify-between gap-3">
      <div className="space-y-1">
        <h3 className="text-base font-semibold">{title}</h3>
        {description ? <p className="text-sm text-muted-foreground">{description}</p> : null}
      </div>
      {controls ? <div className="flex flex-wrap gap-2">{controls}</div> : null}
    </div>
  );
}
