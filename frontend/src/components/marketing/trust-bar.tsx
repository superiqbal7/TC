import { Card, CardContent } from "@/components/ui/card";

const trustItems = [
  {
    title: "Verified tradie profiles",
    detail: "Manual verification checks before visibility.",
  },
  {
    title: "Fast quote windows",
    detail: "Guided jobs help tradies respond with cleaner quotes.",
  },
  {
    title: "Trusted ratings",
    detail: "Review and moderation layers keep quality visible.",
  },
  {
    title: "Clear category coverage",
    detail: "Structured categories improve matching relevance.",
  },
];

export function TrustBar() {
  return (
    <section className="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
      {trustItems.map((item) => (
        <Card key={item.title} className="border-primary/12 bg-card/95">
          <CardContent className="space-y-1 p-4">
            <p className="text-sm font-semibold text-foreground">{item.title}</p>
            <p className="text-xs leading-relaxed text-muted-foreground">{item.detail}</p>
          </CardContent>
        </Card>
      ))}
    </section>
  );
}
