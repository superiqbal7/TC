import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";

interface TrustCardProps {
  title: string;
  detail: string;
  icon?: string;
}

export function TrustCard({ title, detail, icon = "✓" }: TrustCardProps) {
  return (
    <Card className="h-full border-primary/20 bg-card">
      <CardHeader className="pb-2">
        <CardTitle className="flex items-center gap-2 text-[1.06rem]">
          <span className="inline-flex size-8 items-center justify-center rounded-full bg-secondary text-base text-secondary-foreground">
            {icon}
          </span>
          {title}
        </CardTitle>
      </CardHeader>
      <CardContent>
        <p className="text-[0.98rem] text-muted-foreground">{detail}</p>
      </CardContent>
    </Card>
  );
}
