import { Button } from "@/components/ui/button";
import { cn } from "@/lib/utils";

interface ErrorMessageProps {
  message: string;
  onRetry?: () => void;
  className?: string;
}

export function ErrorMessage({ message, onRetry, className }: ErrorMessageProps) {
  return (
    <div
      className={cn(
        "rounded-lg border border-destructive/40 bg-destructive/10 px-4 py-3",
        className
      )}
      role="alert"
      aria-live="polite"
    >
      <p className="text-sm text-destructive">{message}</p>
      {onRetry ? <RetryButton onRetry={onRetry} className="mt-3" /> : null}
    </div>
  );
}

interface RetryButtonProps {
  onRetry: () => void;
  className?: string;
}

export function RetryButton({ onRetry, className }: RetryButtonProps) {
  return (
    <Button type="button" variant="outline" size="sm" onClick={onRetry} className={className}>
      Retry
    </Button>
  );
}

interface InlineFormErrorProps {
  message: string | null;
}

export function InlineFormError({ message }: InlineFormErrorProps) {
  if (!message) {
    return null;
  }

  return (
    <p className="rounded-md border border-destructive/40 bg-destructive/10 px-3 py-2 text-sm text-destructive">
      {message}
    </p>
  );
}
