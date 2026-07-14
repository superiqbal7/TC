interface LeadReasonListProps {
  reason: string;
}

export function LeadReasonList({ reason }: LeadReasonListProps) {
  const items = reason
    .split(";")
    .map((item) => item.trim())
    .filter(Boolean);

  if (items.length === 0) {
    return null;
  }

  return (
    <div className="rounded-xl border border-border bg-muted/25 p-4">
      <p className="text-sm font-semibold text-foreground">Why you received this lead</p>
      <ul className="mt-2 space-y-1.5 text-sm text-muted-foreground">
        {items.map((item) => (
          <li key={item} className="flex items-start gap-2">
            <span className="mt-1 inline-block size-1.5 rounded-full bg-primary" aria-hidden />
            <span className="capitalize">{item}</span>
          </li>
        ))}
      </ul>
    </div>
  );
}
