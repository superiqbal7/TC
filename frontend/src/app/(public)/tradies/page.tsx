"use client";

import { Suspense, useEffect, useMemo, useState } from "react";
import { useRouter, useSearchParams } from "next/navigation";

import { AvailabilityIndicator } from "@/components/availability/availability-indicator";
import { CategoryAvailabilityMap } from "@/components/availability/availability-map";
import { EmptyStateCard } from "@/components/feedback/empty-state-card";
import { ErrorMessage } from "@/components/feedback/error-message";
import {
  CardSkeleton,
  LoadingSkeleton,
  PageLoadingIndicator,
} from "@/components/feedback/loading-skeleton";
import { TradieCard } from "@/components/tradies/tradie-card";
import {
  TradieFilterPanel,
  type TradieFilterState,
} from "@/components/tradies/tradie-filter-panel";
import {
  ActiveFilterChips,
  type ActiveFilterChip,
} from "@/components/tradies/active-filter-chips";
import { DiscoveryChipRow } from "@/components/tradies/discovery-chip-row";
import { PaginationControls } from "@/components/tradies/pagination-controls";
import { PageContainer } from "@/components/layout/page-container";
import { PageHeader } from "@/components/layout/page-header";
import {
  getAvailabilitySnapshot,
  getCategoryAvailability,
  type AvailabilitySnapshotResponse,
  type CategoryAvailabilityItem,
} from "@/lib/api/availability";
import { getCategories, type Category } from "@/lib/api/categories";
import {
  getTradies,
  type TradieProfile,
  type TradieSort,
} from "@/lib/api/tradies";
import { APIClientError } from "@/lib/api/client";
import { useFeatureFlag } from "@/lib/feature-flags";

const defaultFilters: TradieFilterState = {
  search: "",
  category: "",
  suburb: "",
  postcode: "",
  minRating: "",
  verifiedOnly: false,
  featuredOnly: false,
  sort: "featured",
};

const listingPageSize = 12;

export default function TradiesPage() {
  return (
    <Suspense fallback={<TradiesPageFallback />}>
      <TradiesPageContent />
    </Suspense>
  );
}

function TradiesPageContent() {
  const router = useRouter();
  const searchParams = useSearchParams();
  const availabilityHeatmapEnabled = useFeatureFlag("tradie_availability_heatmap", false);
  const activeFilters = useMemo(() => parseFiltersFromParams(searchParams), [searchParams]);
  const page = parsePage(searchParams.get("page"));

  const [filterDraft, setFilterDraft] = useState<TradieFilterState>(activeFilters);
  const [categories, setCategories] = useState<Category[]>([]);
  const [tradies, setTradies] = useState<TradieProfile[]>([]);
  const [total, setTotal] = useState(0);
  const [isLoading, setIsLoading] = useState(true);
  const [isLoadingCategories, setIsLoadingCategories] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [availabilityItems, setAvailabilityItems] = useState<CategoryAvailabilityItem[]>([]);
  const [availabilitySnapshot, setAvailabilitySnapshot] =
    useState<AvailabilitySnapshotResponse | null>(null);
  const [isLoadingAvailability, setIsLoadingAvailability] = useState(false);
  const [availabilityError, setAvailabilityError] = useState<string | null>(null);

  useEffect(() => {
    setFilterDraft(activeFilters);
  }, [activeFilters]);

  useEffect(() => {
    let isActive = true;

    async function loadCategoriesList() {
      try {
        const response = await getCategories(1, 100);
        if (!isActive) {
          return;
        }
        setCategories(response.data.items);
      } catch {
        if (!isActive) {
          return;
        }
        setCategories([]);
      } finally {
        if (isActive) {
          setIsLoadingCategories(false);
        }
      }
    }

    loadCategoriesList();
    return () => {
      isActive = false;
    };
  }, []);

  useEffect(() => {
    let isActive = true;

    async function loadTradies() {
      try {
        setIsLoading(true);
        setError(null);

        const response = await getTradies({
          category: activeFilters.category || undefined,
          suburb: activeFilters.suburb || undefined,
          postcode: activeFilters.postcode || undefined,
          min_rating: activeFilters.minRating ? Number(activeFilters.minRating) : undefined,
          verified: activeFilters.verifiedOnly || undefined,
          featured: activeFilters.featuredOnly || undefined,
          search: activeFilters.search || undefined,
          sort: activeFilters.sort,
          page,
          limit: listingPageSize,
        });
        if (!isActive) {
          return;
        }

        setTradies(response.data.items);
        setTotal(response.data.total);
      } catch (loadError) {
        if (!isActive) {
          return;
        }

        if (loadError instanceof APIClientError) {
          setError(loadError.message);
        } else {
          setError("Failed to load tradie listings.");
        }
        setTradies([]);
        setTotal(0);
      } finally {
        if (isActive) {
          setIsLoading(false);
        }
      }
    }

    loadTradies();
    return () => {
      isActive = false;
    };
  }, [activeFilters, page]);

  useEffect(() => {
    let isActive = true;

    async function loadAvailabilitySignals() {
      const suburb = activeFilters.suburb.trim();
      const postcode = activeFilters.postcode.trim();
      if (!availabilityHeatmapEnabled || (suburb === "" && postcode === "")) {
        setAvailabilityItems([]);
        setAvailabilitySnapshot(null);
        setAvailabilityError(null);
        setIsLoadingAvailability(false);
        return;
      }

      setIsLoadingAvailability(true);
      setAvailabilityError(null);

      try {
        const categoryResponse = await getCategoryAvailability({
          suburb: suburb || undefined,
          postcode: postcode || undefined,
          limit: 6,
        });
        if (!isActive) {
          return;
        }

        if (!categoryResponse.data.enabled) {
          setAvailabilityItems([]);
          setAvailabilitySnapshot(null);
          return;
        }

        setAvailabilityItems(categoryResponse.data.items);

        const selectedCategory = activeFilters.category.trim();
        if (selectedCategory === "") {
          setAvailabilitySnapshot(null);
          return;
        }

        try {
          const snapshotResponse = await getAvailabilitySnapshot({
            category: selectedCategory,
            suburb: suburb || undefined,
            postcode: postcode || undefined,
          });
          if (!isActive) {
            return;
          }
          setAvailabilitySnapshot(
            snapshotResponse.data.enabled ? snapshotResponse.data : null
          );
        } catch {
          if (!isActive) {
            return;
          }
          setAvailabilitySnapshot(null);
        }
      } catch (loadError) {
        if (!isActive) {
          return;
        }

        if (loadError instanceof APIClientError) {
          setAvailabilityError(loadError.message);
        } else {
          setAvailabilityError("Failed to load availability indicators.");
        }
        setAvailabilityItems([]);
        setAvailabilitySnapshot(null);
      } finally {
        if (isActive) {
          setIsLoadingAvailability(false);
        }
      }
    }

    void loadAvailabilitySignals();
    return () => {
      isActive = false;
    };
  }, [
    activeFilters.category,
    activeFilters.postcode,
    activeFilters.suburb,
    availabilityHeatmapEnabled,
  ]);

  const activeChips = useMemo(() => toActiveFilterChips(activeFilters), [activeFilters]);

  const applyFilters = () => {
    const next = buildParams(filterDraft, 1);
    router.push(next ? `/tradies?${next}` : "/tradies");
  };

  const clearFilters = () => {
    router.push("/tradies");
  };

  const removeFilter = (key: string) => {
    const nextDraft: TradieFilterState = { ...activeFilters };
    switch (key) {
      case "search":
      case "category":
      case "suburb":
      case "postcode":
      case "minRating":
        nextDraft[key] = "";
        break;
      case "verifiedOnly":
      case "featuredOnly":
        nextDraft[key] = false;
        break;
      case "sort":
        nextDraft.sort = "featured";
        break;
      default:
        break;
    }

    const next = buildParams(nextDraft, 1);
    router.push(next ? `/tradies?${next}` : "/tradies");
  };

  const handlePageChange = (nextPage: number) => {
    const query = buildParams(activeFilters, nextPage);
    router.push(query ? `/tradies?${query}` : "/tradies");
  };

  return (
    <PageContainer className="space-y-6">
      <PageHeader
        title="Tradies"
        description="Search and filter tradies by category, location, rating, and trust signals."
      />

      <DiscoveryChipRow />

      <TradieFilterPanel
        filters={filterDraft}
        categories={categories}
        onChange={setFilterDraft}
        onApply={applyFilters}
        onClear={clearFilters}
      />

      <ActiveFilterChips chips={activeChips} onRemove={removeFilter} onClearAll={clearFilters} />

      {isLoadingCategories ? <LoadingSkeleton className="h-8 w-56" /> : null}
      {error ? (
        <ErrorMessage
          message={error}
          onRetry={() => {
            router.refresh();
          }}
        />
      ) : null}
      {isLoading ? <PageLoadingIndicator label="Refreshing tradie results..." /> : null}

      {availabilityHeatmapEnabled &&
      (activeFilters.suburb.trim() !== "" || activeFilters.postcode.trim() !== "") ? (
        <section className="space-y-4">
          <PageHeader
            title="Availability heatmap"
            description="Deterministic availability signals for your selected suburb/postcode."
          />

          {availabilityError ? <ErrorMessage message={availabilityError} /> : null}
          {isLoadingAvailability ? (
            <PageLoadingIndicator label="Loading availability signals..." />
          ) : null}

          {!isLoadingAvailability && availabilitySnapshot?.enabled ? (
            <AvailabilityIndicator
              title={`${availabilitySnapshot.category ?? "Selected category"} snapshot`}
              subtitle={availabilitySnapshot.location}
              level={availabilitySnapshot.availability_level ?? "medium"}
              score={availabilitySnapshot.availability_score ?? 0}
              activeTradies={availabilitySnapshot.active_tradies ?? 0}
              recentJobs={availabilitySnapshot.recent_jobs ?? 0}
              recentQuotes={availabilitySnapshot.recent_quotes ?? 0}
              avgResponseMinutes={availabilitySnapshot.avg_response_minutes}
            />
          ) : null}

          {!isLoadingAvailability && availabilityItems.length > 0 ? (
            <CategoryAvailabilityMap
              title="Category availability in this area"
              description="Use this as a quote-speed expectation signal before contacting tradies."
              items={availabilityItems}
              locationLabel={buildLocationLabel(activeFilters.suburb, activeFilters.postcode)}
            />
          ) : null}
        </section>
      ) : null}

      {!isLoading && !error ? (
        <p className="text-sm text-muted-foreground">
          Showing {tradies.length} of {total} tradie{total === 1 ? "" : "s"}.
        </p>
      ) : null}

      {!isLoading && !error && tradies.length === 0 ? (
        <EmptyStateCard
          title="No tradies found"
          description="No tradie listings match your current filters. Clear filters or adjust location/category to broaden results."
          ctaLabel="Clear filters"
          ctaHref="/tradies"
        />
      ) : null}

      {isLoading ? (
        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {Array.from({ length: 6 }).map((_, index) => (
            <CardSkeleton key={index} lines={3} />
          ))}
        </div>
      ) : tradies.length > 0 ? (
        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {tradies.map((tradie) => (
            <TradieCard key={tradie.id} tradie={tradie} />
          ))}
        </div>
      ) : null}

      {!isLoading && !error ? (
        <PaginationControls
          page={page}
          pageSize={listingPageSize}
          total={total}
          onPageChange={handlePageChange}
        />
      ) : null}
    </PageContainer>
  );
}

function TradiesPageFallback() {
  return (
    <PageContainer className="space-y-6">
      <PageHeader
        title="Tradies"
        description="Search and filter tradies by category, location, rating, and trust signals."
      />
      <PageLoadingIndicator label="Loading tradie discovery..." />
    </PageContainer>
  );
}

function parseFiltersFromParams(params: URLSearchParams): TradieFilterState {
  const sort = params.get("sort") as TradieSort | null;

  return {
    search: params.get("search") ?? "",
    category: params.get("category") ?? "",
    suburb: params.get("suburb") ?? "",
    postcode: params.get("postcode") ?? "",
    minRating: params.get("min_rating") ?? "",
    verifiedOnly: params.get("verified") === "true",
    featuredOnly: params.get("featured") === "true",
    sort: sort && isAllowedSort(sort) ? sort : defaultFilters.sort,
  };
}

function buildParams(filters: TradieFilterState, page: number) {
  const params = new URLSearchParams();
  const normalized = normalizeFilters(filters);

  if (normalized.search) {
    params.set("search", normalized.search);
  }
  if (normalized.category) {
    params.set("category", normalized.category);
  }
  if (normalized.suburb) {
    params.set("suburb", normalized.suburb);
  }
  if (normalized.postcode) {
    params.set("postcode", normalized.postcode);
  }
  if (normalized.minRating) {
    params.set("min_rating", normalized.minRating);
  }
  if (normalized.verifiedOnly) {
    params.set("verified", "true");
  }
  if (normalized.featuredOnly) {
    params.set("featured", "true");
  }
  if (normalized.sort !== defaultFilters.sort) {
    params.set("sort", normalized.sort);
  }
  if (page > 1) {
    params.set("page", String(page));
  }

  return params.toString();
}

function normalizeFilters(filters: TradieFilterState): TradieFilterState {
  return {
    ...filters,
    search: filters.search.trim(),
    category: filters.category.trim(),
    suburb: filters.suburb.trim(),
    postcode: filters.postcode.trim(),
    minRating: filters.minRating.trim(),
  };
}

function parsePage(pageRaw: string | null) {
  if (!pageRaw) {
    return 1;
  }
  const parsed = Number(pageRaw);
  if (!Number.isFinite(parsed) || parsed <= 0) {
    return 1;
  }
  return Math.floor(parsed);
}

function toActiveFilterChips(filters: TradieFilterState): ActiveFilterChip[] {
  const chips: ActiveFilterChip[] = [];
  if (filters.search) {
    chips.push({ key: "search", label: `Search: ${filters.search}` });
  }
  if (filters.category) {
    chips.push({ key: "category", label: `Category: ${filters.category}` });
  }
  if (filters.suburb) {
    chips.push({ key: "suburb", label: `Suburb: ${filters.suburb}` });
  }
  if (filters.postcode) {
    chips.push({ key: "postcode", label: `Postcode: ${filters.postcode}` });
  }
  if (filters.minRating) {
    chips.push({ key: "minRating", label: `Min rating: ${filters.minRating}+` });
  }
  if (filters.verifiedOnly) {
    chips.push({ key: "verifiedOnly", label: "Verified only" });
  }
  if (filters.featuredOnly) {
    chips.push({ key: "featuredOnly", label: "Featured only" });
  }
  if (filters.sort !== defaultFilters.sort) {
    chips.push({ key: "sort", label: `Sort: ${filters.sort}` });
  }

  return chips;
}

function buildLocationLabel(suburb: string, postcode: string) {
  const normalizedSuburb = suburb.trim();
  const normalizedPostcode = postcode.trim();
  if (normalizedSuburb && normalizedPostcode) {
    return `${normalizedSuburb} ${normalizedPostcode}`;
  }
  return normalizedSuburb || normalizedPostcode || "";
}

function isAllowedSort(sort: string): sort is TradieSort {
  return (
    sort === "featured" ||
    sort === "rating_desc" ||
    sort === "rating_asc" ||
    sort === "newest" ||
    sort === "name_asc" ||
    sort === "name_desc"
  );
}
