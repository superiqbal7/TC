"use client";

import { type ChangeEvent } from "react";

import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import type { Category } from "@/lib/api/categories";
import type { TradieSort } from "@/lib/api/tradies";

export interface TradieFilterState {
  search: string;
  category: string;
  suburb: string;
  postcode: string;
  minRating: string;
  verifiedOnly: boolean;
  featuredOnly: boolean;
  sort: TradieSort;
}

interface TradieFilterPanelProps {
  filters: TradieFilterState;
  categories: Category[];
  onChange: (next: TradieFilterState) => void;
  onApply: () => void;
  onClear: () => void;
}

const sortOptions: Array<{ label: string; value: TradieSort }> = [
  { label: "Featured first", value: "featured" },
  { label: "Highest rating", value: "rating_desc" },
  { label: "Lowest rating", value: "rating_asc" },
  { label: "Newest", value: "newest" },
  { label: "Business name (A-Z)", value: "name_asc" },
  { label: "Business name (Z-A)", value: "name_desc" },
];

const minRatingOptions = [
  { label: "Any rating", value: "" },
  { label: "1+ stars", value: "1" },
  { label: "2+ stars", value: "2" },
  { label: "3+ stars", value: "3" },
  { label: "4+ stars", value: "4" },
  { label: "5 stars", value: "5" },
];

export function TradieFilterPanel({
  filters,
  categories,
  onChange,
  onApply,
  onClear,
}: TradieFilterPanelProps) {
  const update = (patch: Partial<TradieFilterState>) => {
    onChange({ ...filters, ...patch });
  };

  const updateField = <K extends keyof TradieFilterState>(
    field: K,
    value: TradieFilterState[K]
  ) => {
    onChange({ ...filters, [field]: value });
  };

  const onTextInput = (field: "search" | "suburb" | "postcode") => {
    return (event: ChangeEvent<HTMLInputElement>) => updateField(field, event.target.value);
  };

  return (
    <Card className="border-border/80 bg-card/95 shadow-[var(--soft-shadow)]">
      <CardHeader>
        <CardTitle className="text-base">Search and Filters</CardTitle>
      </CardHeader>
      <CardContent className="space-y-4">
        <Input
          placeholder="Search by business name or description"
          value={filters.search}
          onChange={onTextInput("search")}
        />

        <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
          <label className="space-y-1 text-sm">
            <span className="font-medium">Category</span>
            <select
              className="flex h-11 w-full rounded-xl border border-input bg-background px-3 py-1 text-sm shadow-sm outline-none focus-visible:border-primary focus-visible:ring-2 focus-visible:ring-primary/20"
              value={filters.category}
              onChange={(event) => update({ category: event.target.value })}
            >
              <option value="">All categories</option>
              {categories.map((category) => (
                <option key={category.id} value={category.slug}>
                  {category.name}
                </option>
              ))}
            </select>
          </label>

          <label className="space-y-1 text-sm">
            <span className="font-medium">Suburb</span>
            <Input
              placeholder="Parramatta"
              value={filters.suburb}
              onChange={onTextInput("suburb")}
            />
          </label>

          <label className="space-y-1 text-sm">
            <span className="font-medium">Postcode</span>
            <Input
              placeholder="2150"
              value={filters.postcode}
              onChange={onTextInput("postcode")}
            />
          </label>

          <label className="space-y-1 text-sm">
            <span className="font-medium">Minimum rating</span>
            <select
              className="flex h-11 w-full rounded-xl border border-input bg-background px-3 py-1 text-sm shadow-sm outline-none focus-visible:border-primary focus-visible:ring-2 focus-visible:ring-primary/20"
              value={filters.minRating}
              onChange={(event) => update({ minRating: event.target.value })}
            >
              {minRatingOptions.map((option) => (
                <option key={option.value || "any"} value={option.value}>
                  {option.label}
                </option>
              ))}
            </select>
          </label>

          <label className="space-y-1 text-sm">
            <span className="font-medium">Sort</span>
            <select
              className="flex h-11 w-full rounded-xl border border-input bg-background px-3 py-1 text-sm shadow-sm outline-none focus-visible:border-primary focus-visible:ring-2 focus-visible:ring-primary/20"
              value={filters.sort}
              onChange={(event) => update({ sort: event.target.value as TradieSort })}
            >
              {sortOptions.map((option) => (
                <option key={option.value} value={option.value}>
                  {option.label}
                </option>
              ))}
            </select>
          </label>

          <div className="space-y-2 rounded-xl border border-border/70 bg-background p-3 text-sm">
            <p className="font-medium">Trust filters</p>
            <label className="flex items-center gap-2">
              <input
                type="checkbox"
                checked={filters.verifiedOnly}
                onChange={(event) => update({ verifiedOnly: event.target.checked })}
              />
              <span>Verified only</span>
            </label>
            <label className="flex items-center gap-2">
              <input
                type="checkbox"
                checked={filters.featuredOnly}
                onChange={(event) => update({ featuredOnly: event.target.checked })}
              />
              <span>Featured only</span>
            </label>
          </div>
        </div>

        <div className="flex flex-wrap gap-2">
          <Button type="button" onClick={onApply}>
            Apply filters
          </Button>
          <Button type="button" variant="outline" onClick={onClear}>
            Clear filters
          </Button>
        </div>
      </CardContent>
    </Card>
  );
}
