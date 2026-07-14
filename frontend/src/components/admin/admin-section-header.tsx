interface AdminSectionHeaderProps {
  title: string;
  description?: string;
}

export function AdminSectionHeader({ title, description }: AdminSectionHeaderProps) {
  return (
    <div className="space-y-1">
      <h2 className="text-lg font-semibold tracking-tight">{title}</h2>
      {description ? <p className="text-sm text-muted-foreground">{description}</p> : null}
    </div>
  );
}
