import { cn } from "@/lib/utils";

interface LoadingSkeletonProps {
  className?: string;
}

export function LoadingSkeleton({ className }: LoadingSkeletonProps) {
  return <div className={cn("animate-pulse rounded-md bg-muted", className)} />;
}

interface CardSkeletonProps {
  lines?: number;
}

export function CardSkeleton({ lines = 3 }: CardSkeletonProps) {
  return (
    <div className="space-y-3 rounded-lg border border-border bg-card p-4">
      <LoadingSkeleton className="h-5 w-2/3" />
      {Array.from({ length: lines }).map((_, index) => (
        <LoadingSkeleton key={index} className="h-4 w-full" />
      ))}
      <LoadingSkeleton className="h-8 w-28" />
    </div>
  );
}

interface PageLoadingIndicatorProps {
  label?: string;
}

export function PageLoadingIndicator({
  label = "Loading content...",
}: PageLoadingIndicatorProps) {
  return (
    <div className="rounded-lg border border-border bg-muted/30 px-4 py-3">
      <p className="text-sm text-muted-foreground">{label}</p>
    </div>
  );
}

interface TableRowSkeletonProps {
  rows?: number;
  cols?: number;
}

export function TableRowSkeleton({ rows = 5, cols = 5 }: TableRowSkeletonProps) {
  return (
    <div className="overflow-x-auto rounded-md border border-border">
      <table className="min-w-full">
        <tbody>
          {Array.from({ length: rows }).map((_, rowIndex) => (
            <tr key={rowIndex} className="border-b border-border last:border-b-0">
              {Array.from({ length: cols }).map((__, colIndex) => (
                <td key={colIndex} className="px-3 py-3">
                  <LoadingSkeleton className="h-4 w-full max-w-[180px]" />
                </td>
              ))}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
