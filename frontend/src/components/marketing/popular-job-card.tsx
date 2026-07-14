import Link from "next/link";

import { type PopularJobType } from "@/lib/discovery/popular-jobs";

interface PopularJobCardProps {
  job: PopularJobType;
  toneIndex?: number;
}

const cardToneClasses = [
  "border-sky-200/85 bg-gradient-to-br from-sky-50 via-white to-sky-100/80 dark:border-sky-900/45 dark:from-sky-950/35 dark:via-card dark:to-sky-900/20",
  "border-indigo-200/85 bg-gradient-to-br from-indigo-50 via-white to-indigo-100/80 dark:border-indigo-900/45 dark:from-indigo-950/35 dark:via-card dark:to-indigo-900/20",
  "border-emerald-200/85 bg-gradient-to-br from-emerald-50 via-white to-emerald-100/80 dark:border-emerald-900/45 dark:from-emerald-950/35 dark:via-card dark:to-emerald-900/20",
  "border-amber-200/85 bg-gradient-to-br from-amber-50 via-white to-amber-100/80 dark:border-amber-900/45 dark:from-amber-950/35 dark:via-card dark:to-amber-900/20",
  "border-rose-200/85 bg-gradient-to-br from-rose-50 via-white to-rose-100/80 dark:border-rose-900/45 dark:from-rose-950/35 dark:via-card dark:to-rose-900/20",
  "border-violet-200/85 bg-gradient-to-br from-violet-50 via-white to-violet-100/80 dark:border-violet-900/45 dark:from-violet-950/35 dark:via-card dark:to-violet-900/20",
];

const iconToneClasses = [
  "from-sky-200 to-sky-100 ring-sky-300/70 dark:from-sky-900/70 dark:to-sky-800/60 dark:ring-sky-700/60",
  "from-indigo-200 to-indigo-100 ring-indigo-300/70 dark:from-indigo-900/70 dark:to-indigo-800/60 dark:ring-indigo-700/60",
  "from-emerald-200 to-emerald-100 ring-emerald-300/70 dark:from-emerald-900/70 dark:to-emerald-800/60 dark:ring-emerald-700/60",
  "from-amber-200 to-amber-100 ring-amber-300/70 dark:from-amber-900/70 dark:to-amber-800/60 dark:ring-amber-700/60",
  "from-rose-200 to-rose-100 ring-rose-300/70 dark:from-rose-900/70 dark:to-rose-800/60 dark:ring-rose-700/60",
  "from-violet-200 to-violet-100 ring-violet-300/70 dark:from-violet-900/70 dark:to-violet-800/60 dark:ring-violet-700/60",
];

export function PopularJobCard({ job, toneIndex = 0 }: PopularJobCardProps) {
  const paletteIndex = Math.abs(toneIndex) % cardToneClasses.length;

  return (
    <Link
      href={`/start-job?need=${encodeURIComponent(job.name)}`}
      className={`group flex h-full items-start gap-3 rounded-2xl border p-4 shadow-[var(--soft-shadow)] transition-all hover:-translate-y-0.5 hover:shadow-[var(--hard-shadow)] ${cardToneClasses[paletteIndex]}`}
    >
      <span
        className={`inline-flex size-11 items-center justify-center rounded-xl bg-gradient-to-br text-[1.35rem] ring-1 ${iconToneClasses[paletteIndex]}`}
        aria-hidden="true"
      >
        {job.icon}
      </span>
      <span>
        <span className="block text-[1.02rem] font-semibold tracking-tight text-foreground">
          {job.name}
        </span>
        <span className="mt-1 block text-sm leading-relaxed text-foreground/75">
          {job.shortDescription}
        </span>
      </span>
    </Link>
  );
}
