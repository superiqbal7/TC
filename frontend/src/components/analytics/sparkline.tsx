import { cn } from "@/lib/utils";

type SparklineTone = "primary" | "success" | "warning" | "danger" | "neutral";

interface SparklineProps {
  points: number[];
  className?: string;
  tone?: SparklineTone;
}

export function Sparkline({ points, className, tone = "primary" }: SparklineProps) {
  if (points.length < 2) {
    return <div className={cn("h-10 w-full rounded-lg bg-muted/70", className)} />;
  }

  const min = Math.min(...points);
  const max = Math.max(...points);
  const range = Math.max(max - min, 1);
  const width = 100;
  const height = 32;
  const step = width / (points.length - 1);

  const path = points
    .map((point, index) => {
      const x = index * step;
      const normalized = (point - min) / range;
      const y = height - normalized * height;
      return `${index === 0 ? "M" : "L"}${x.toFixed(2)},${y.toFixed(2)}`;
    })
    .join(" ");

  const areaPath = `${path} L ${width},${height} L 0,${height} Z`;

  const stroke = toneToStroke(tone);
  const fill = toneToFill(tone);

  return (
    <svg
      viewBox={`0 0 ${width} ${height}`}
      className={cn("h-10 w-full overflow-visible", className)}
      aria-hidden="true"
    >
      <path d={areaPath} fill={fill} />
      <path d={path} fill="none" stroke={stroke} strokeWidth="2.1" strokeLinejoin="round" />
    </svg>
  );
}

function toneToStroke(tone: SparklineTone) {
  switch (tone) {
    case "success":
      return "var(--success)";
    case "warning":
      return "var(--warning)";
    case "danger":
      return "var(--danger)";
    case "neutral":
      return "var(--muted-foreground)";
    default:
      return "var(--primary)";
  }
}

function toneToFill(tone: SparklineTone) {
  switch (tone) {
    case "success":
      return "color-mix(in srgb, var(--success) 18%, transparent)";
    case "warning":
      return "color-mix(in srgb, var(--warning) 18%, transparent)";
    case "danger":
      return "color-mix(in srgb, var(--danger) 18%, transparent)";
    case "neutral":
      return "color-mix(in srgb, var(--muted-foreground) 12%, transparent)";
    default:
      return "color-mix(in srgb, var(--primary) 20%, transparent)";
  }
}
