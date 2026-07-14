"use client";

import { useEffect, useRef, useState } from "react";
import { ChevronLeft, ChevronRight } from "lucide-react";

import { PopularJobCard } from "@/components/marketing/popular-job-card";
import { Button } from "@/components/ui/button";
import { type PopularJobType } from "@/lib/discovery/popular-jobs";

interface PopularJobsCarouselProps {
  jobs: PopularJobType[];
}

export function PopularJobsCarousel({ jobs }: PopularJobsCarouselProps) {
  const scrollerRef = useRef<HTMLDivElement | null>(null);
  const [isPaused, setIsPaused] = useState(false);

  const scrollByPage = (direction: 1 | -1) => {
    const node = scrollerRef.current;
    if (!node) {
      return;
    }

    const maxScrollLeft = node.scrollWidth - node.clientWidth;
    const step = Math.max(220, Math.round(node.clientWidth * 0.88));

    if (direction === 1) {
      if (node.scrollLeft + step >= maxScrollLeft - 4) {
        node.scrollTo({ left: 0, behavior: "smooth" });
        return;
      }
      node.scrollBy({ left: step, behavior: "smooth" });
      return;
    }

    if (node.scrollLeft <= 4) {
      node.scrollTo({ left: maxScrollLeft, behavior: "smooth" });
      return;
    }
    node.scrollBy({ left: -step, behavior: "smooth" });
  };

  useEffect(() => {
    if (isPaused || jobs.length < 2) {
      return;
    }

    const intervalID = window.setInterval(() => {
      scrollByPage(1);
    }, 4200);

    return () => {
      window.clearInterval(intervalID);
    };
  }, [isPaused, jobs.length]);

  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between gap-3">
        <p className="text-xs font-semibold uppercase tracking-[0.16em] text-muted-foreground">
          Swipe or use arrows
        </p>
        <div className="flex items-center gap-2">
          <Button
            type="button"
            size="icon"
            variant="outline"
            className="size-9 rounded-full"
            onClick={() => scrollByPage(-1)}
            aria-label="Show previous popular jobs"
          >
            <ChevronLeft className="size-4" />
          </Button>
          <Button
            type="button"
            size="icon"
            variant="outline"
            className="size-9 rounded-full"
            onClick={() => scrollByPage(1)}
            aria-label="Show next popular jobs"
          >
            <ChevronRight className="size-4" />
          </Button>
        </div>
      </div>

      <div
        ref={scrollerRef}
        onMouseEnter={() => setIsPaused(true)}
        onMouseLeave={() => setIsPaused(false)}
        onFocusCapture={() => setIsPaused(true)}
        onBlurCapture={() => setIsPaused(false)}
        className="flex snap-x snap-mandatory gap-3 overflow-x-auto pb-1 [scrollbar-width:none] [&::-webkit-scrollbar]:hidden"
      >
        {jobs.map((job, index) => (
          <div
            key={job.name}
            className="min-w-[84%] snap-start sm:min-w-[47%] lg:min-w-[32%] xl:min-w-[24.25%]"
          >
            <PopularJobCard job={job} toneIndex={index} />
          </div>
        ))}
      </div>
    </div>
  );
}
