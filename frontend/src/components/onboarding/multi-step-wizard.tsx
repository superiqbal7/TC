import { type ReactNode } from "react";

import { StepProgressBar } from "@/components/onboarding/step-progress-bar";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";

interface MultiStepWizardProps {
  title: string;
  subtitle: string;
  steps: string[];
  currentStep: number;
  onNext: () => void;
  onBack: () => void;
  onSubmit?: () => void;
  nextLabel?: string;
  backLabel?: string;
  isSubmitting?: boolean;
  canProceed?: boolean;
  children: ReactNode;
}

export function MultiStepWizard({
  title,
  subtitle,
  steps,
  currentStep,
  onNext,
  onBack,
  onSubmit,
  nextLabel = "Continue",
  backLabel = "Back",
  isSubmitting = false,
  canProceed = true,
  children,
}: MultiStepWizardProps) {
  const isLast = currentStep >= steps.length;

  return (
    <Card className="border-border/80 bg-card/95">
      <CardHeader className="space-y-3">
        <p className="text-xs font-semibold uppercase tracking-[0.14em] text-primary">
          Guided flow
        </p>
        <CardTitle className="text-2xl">{title}</CardTitle>
        <p className="text-sm text-muted-foreground">{subtitle}</p>
        <StepProgressBar steps={steps} currentStep={currentStep} />
      </CardHeader>
      <CardContent className="space-y-6">
        <div>{children}</div>
        <div className="flex flex-wrap justify-between gap-2 border-t border-border/80 pt-4">
          <Button
            type="button"
            variant="outline"
            onClick={onBack}
            disabled={currentStep === 1 || isSubmitting}
          >
            {backLabel}
          </Button>
          {isLast ? (
            <Button
              type="button"
              variant="cta"
              onClick={onSubmit}
              disabled={!canProceed || isSubmitting}
            >
              {isSubmitting ? "Submitting..." : nextLabel}
            </Button>
          ) : (
            <Button type="button" onClick={onNext} disabled={!canProceed || isSubmitting}>
              {nextLabel}
            </Button>
          )}
        </div>
      </CardContent>
    </Card>
  );
}
