"use client";

import { cn } from "@/lib/utils";

interface StarRatingInputProps {
  value: number;
  onChange: (next: number) => void;
  max?: number;
  disabled?: boolean;
}

export function StarRatingInput({
  value,
  onChange,
  max = 5,
  disabled = false,
}: StarRatingInputProps) {
  return (
    <div className="inline-flex items-center gap-1" role="radiogroup" aria-label="Rating">
      {Array.from({ length: max }).map((_, index) => {
        const starValue = index + 1;
        const active = starValue <= value;

        return (
          <button
            key={starValue}
            type="button"
            role="radio"
            aria-checked={value === starValue}
            disabled={disabled}
            className={cn(
              "text-2xl leading-none transition-colors",
              active ? "text-amber-500" : "text-zinc-300",
              disabled ? "cursor-not-allowed opacity-70" : "cursor-pointer hover:text-amber-500"
            )}
            onClick={() => onChange(starValue)}
          >
            ★
          </button>
        );
      })}
    </div>
  );
}
