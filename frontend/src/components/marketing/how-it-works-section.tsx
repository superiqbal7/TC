import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";

const customerSteps = [
  "Describe your job in guided steps",
  "Get matched tradies and compare quotes",
  "Choose confidently and review after completion",
];

const tradieSteps = [
  "Join with service area and trade categories",
  "Receive relevant leads in your dashboard",
  "Quote faster and build reputation with reviews",
];

function JourneyColumn({
  title,
  steps,
}: {
  title: string;
  steps: string[];
}) {
  return (
    <Card className="h-full">
      <CardHeader>
        <CardTitle className="text-lg">{title}</CardTitle>
      </CardHeader>
      <CardContent>
        <ol className="space-y-3">
          {steps.map((step, index) => (
            <li key={step} className="flex items-start gap-3">
              <span className="inline-flex size-6 shrink-0 items-center justify-center rounded-full bg-secondary text-xs font-semibold text-secondary-foreground">
                {index + 1}
              </span>
              <p className="text-sm text-muted-foreground">{step}</p>
            </li>
          ))}
        </ol>
      </CardContent>
    </Card>
  );
}

export function HowItWorksSection() {
  return (
    <section className="space-y-4">
      <div className="space-y-2">
        <p className="text-xs font-semibold uppercase tracking-[0.14em] text-primary">How it works</p>
        <h2 className="text-2xl font-semibold tracking-tight sm:text-3xl">
          Built for both customers and tradies
        </h2>
      </div>

      <div className="grid gap-4 lg:grid-cols-2">
        <JourneyColumn title="For customers" steps={customerSteps} />
        <JourneyColumn title="For tradies" steps={tradieSteps} />
      </div>
    </section>
  );
}
