"use client";

import Link from "next/link";
import { MessageCircleQuestion } from "lucide-react";

import { Button } from "@/components/ui/button";

export function FloatingHelpWidget() {
  return (
    <div className="fixed right-4 bottom-4 z-40 w-[min(320px,calc(100vw-2rem))] rounded-2xl border border-border bg-card/95 p-3 shadow-[var(--hard-shadow)] backdrop-blur md:right-6 md:bottom-6">
      <div className="flex items-start gap-3">
        <span className="inline-flex size-9 shrink-0 items-center justify-center rounded-xl bg-secondary text-secondary-foreground">
          <MessageCircleQuestion className="size-4.5" />
        </span>
        <div className="space-y-2">
          <p className="text-sm font-semibold text-foreground">Need help posting a job?</p>
          <p className="text-xs text-muted-foreground">
            Use the guided flow to describe your job in plain language and get quotes faster.
          </p>
          <div className="flex flex-wrap gap-2">
            <Link href="/start-job">
              <Button size="sm" variant="cta">
                Start now
              </Button>
            </Link>
            <Link href="/for-tradies">
              <Button size="sm" variant="outline">
                For tradies
              </Button>
            </Link>
          </div>
        </div>
      </div>
    </div>
  );
}
