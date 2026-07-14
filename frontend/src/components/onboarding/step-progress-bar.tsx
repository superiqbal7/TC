import { cn } from "@/lib/utils";

interface StepProgressBarProps {
  steps: string[];
  currentStep: number;
}

export function StepProgressBar({ steps, currentStep }: StepProgressBarProps) {
  const progressRatio = steps.length > 1 ? (currentStep - 1) / (steps.length - 1) : 1;
  const progressWidth = `${Math.max(0, Math.min(100, progressRatio * 100))}%`;

  return (
    <div className="space-y-3">
      <div className="h-2 w-full overflow-hidden rounded-full bg-muted">
        <div
          className="h-full rounded-full bg-primary transition-all duration-300"
          style={{ width: progressWidth }}
        />
      </div>
      <div className="flex flex-wrap gap-2">
        {steps.map((step, index) => {
          const stepNumber = index + 1;
          const isCompleted = stepNumber < currentStep;
          const isCurrent = stepNumber === currentStep;

          return (
            <div
              key={step}
              className={cn(
                "inline-flex items-center gap-2 rounded-lg border px-2 py-1 text-xs",
                isCurrent
                  ? "border-primary bg-primary/10 text-primary"
                  : isCompleted
                    ? "border-secondary bg-secondary text-secondary-foreground"
                    : "border-border bg-background text-muted-foreground"
              )}
            >
              <span className="font-semibold">{stepNumber}</span>
              <span>{step}</span>
            </div>
          );
        })}
      </div>
    </div>
  );
}
