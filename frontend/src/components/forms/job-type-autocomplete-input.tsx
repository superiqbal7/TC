"use client";

import { useMemo, useState } from "react";

import { Input } from "@/components/ui/input";
import { popularJobTypes } from "@/lib/discovery/popular-jobs";
import type { Category } from "@/lib/api/categories";

interface JobTypeSelection {
  label: string;
  categorySlugHint?: string;
}

interface JobTypeAutocompleteInputProps {
  id: string;
  value: string;
  categories?: Category[];
  placeholder?: string;
  onChange: (value: string) => void;
  onSelect: (selection: JobTypeSelection) => void;
  disabled?: boolean;
}

export function JobTypeAutocompleteInput({
  id,
  value,
  categories = [],
  placeholder = "e.g. leaking tap, electrical fault, garden cleanup",
  onChange,
  onSelect,
  disabled = false,
}: JobTypeAutocompleteInputProps) {
  const [isOpen, setIsOpen] = useState(false);

  const suggestions = useMemo(() => {
    const query = value.trim().toLowerCase();
    if (query === "") {
      return popularJobTypes.slice(0, 8);
    }

    const categoryMatches = categories
      .filter(
        (category) =>
          category.name.toLowerCase().includes(query) ||
          category.slug.toLowerCase().includes(query)
      )
      .map((category) => ({
        name: category.name,
        icon: "📂",
        categoryHint: category.slug,
        shortDescription: "Category suggestion",
      }));

    const jobMatches = popularJobTypes.filter((item) => {
      return (
        item.name.toLowerCase().includes(query) ||
        item.shortDescription.toLowerCase().includes(query)
      );
    });

    const merged = [...categoryMatches, ...jobMatches];
    const unique: typeof merged = [];
    for (const item of merged) {
      if (unique.some((existing) => existing.name === item.name)) {
        continue;
      }
      unique.push(item);
      if (unique.length >= 10) {
        break;
      }
    }
    return unique;
  }, [categories, value]);

  return (
    <div className="relative">
      <Input
        id={id}
        value={value}
        disabled={disabled}
        placeholder={placeholder}
        onFocus={() => setIsOpen(true)}
        onBlur={() => {
          window.setTimeout(() => setIsOpen(false), 120);
        }}
        onChange={(event) => {
          onChange(event.target.value);
          setIsOpen(true);
        }}
        autoComplete="off"
      />

      {isOpen && suggestions.length > 0 ? (
        <div className="absolute z-20 mt-2 max-h-72 w-full overflow-auto rounded-xl border border-border bg-popover p-1 shadow-[var(--hard-shadow)]">
          {suggestions.map((suggestion) => (
            <button
              key={suggestion.name}
              type="button"
              onMouseDown={(event) => {
                event.preventDefault();
                onChange(suggestion.name);
                onSelect({
                  label: suggestion.name,
                  categorySlugHint: suggestion.categoryHint,
                });
                setIsOpen(false);
              }}
              className="flex w-full items-start gap-3 rounded-lg px-3 py-2.5 text-left transition-colors hover:bg-muted"
            >
              <span className="pt-0.5 text-xl">{suggestion.icon}</span>
              <span>
                <span className="block text-[0.98rem] font-semibold text-foreground">
                  {suggestion.name}
                </span>
                <span className="block text-sm text-muted-foreground">
                  {suggestion.shortDescription}
                </span>
              </span>
            </button>
          ))}
        </div>
      ) : null}
    </div>
  );
}
