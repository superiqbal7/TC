import Link from "next/link";

import type { Category } from "@/lib/api/categories";

interface CategoryFeatureCardProps {
  category: Category;
}

export function CategoryFeatureCard({ category }: CategoryFeatureCardProps) {
  return (
    <Link
      href={`/tradies?category=${encodeURIComponent(category.slug)}`}
      className="group block rounded-2xl border border-border/80 bg-card/95 p-4 shadow-[var(--soft-shadow)] transition-all hover:-translate-y-0.5 hover:border-primary/35 hover:shadow-[0_18px_38px_rgba(20,56,112,0.16)]"
    >
      <p className="text-base font-semibold text-foreground">{category.name}</p>
      <p className="mt-1 text-sm text-muted-foreground line-clamp-2">
        {category.description || "Browse providers in this category."}
      </p>
      <p className="mt-3 text-xs font-semibold uppercase tracking-[0.12em] text-primary">
        View tradies
      </p>
    </Link>
  );
}
