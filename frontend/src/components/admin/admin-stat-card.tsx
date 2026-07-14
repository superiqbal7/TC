import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";

interface AdminStatCardProps {
  title: string;
  value: number;
  subtitle?: string;
}

export function AdminStatCard({ title, value, subtitle }: AdminStatCardProps) {
  return (
    <Card className="transition-shadow hover:shadow-sm">
      <CardHeader className="pb-2">
        <CardTitle className="text-sm font-medium text-muted-foreground">{title}</CardTitle>
      </CardHeader>
      <CardContent>
        <p className="text-2xl font-semibold tracking-tight">{value}</p>
        {subtitle ? <p className="text-xs text-muted-foreground">{subtitle}</p> : null}
      </CardContent>
    </Card>
  );
}
