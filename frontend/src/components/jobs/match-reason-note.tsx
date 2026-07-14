interface MatchReasonNoteProps {
  reason: string;
}

export function MatchReasonNote({ reason }: MatchReasonNoteProps) {
  return (
    <p className="rounded-md border border-dashed border-border bg-muted/40 px-3 py-2 text-xs text-muted-foreground">
      {reason}
    </p>
  );
}
