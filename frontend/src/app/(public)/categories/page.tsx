"use client";

import { useEffect, useState } from "react";

import { CategoryAvailabilityMap, SuburbAvailabilityMap } from "@/components/availability/availability-map";
import { EmptyStateCard } from "@/components/feedback/empty-state-card";
import { ErrorMessage } from "@/components/feedback/error-message";
import { CardSkeleton, PageLoadingIndicator } from "@/components/feedback/loading-skeleton";
import { PageContainer } from "@/components/layout/page-container";
import { PageHeader } from "@/components/layout/page-header";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import {
  getCategoryAvailability,
  getSuburbAvailability,
  type CategoryAvailabilityItem,
  type SuburbAvailabilityItem,
} from "@/lib/api/availability";
import { getCategories, type Category } from "@/lib/api/categories";
import { APIClientError } from "@/lib/api/client";
import { useFeatureFlag } from "@/lib/feature-flags";

export default function CategoriesPage() {
  const availabilityHeatmapEnabled = useFeatureFlag("tradie_availability_heatmap", false);
  const [categories, setCategories] = useState<Category[]>([]);
  const [isLoading, setIsLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [availabilitySuburb, setAvailabilitySuburb] = useState("");
  const [availabilityPostcode, setAvailabilityPostcode] = useState("2500");
  const [selectedCategory, setSelectedCategory] = useState("");
  const [isLoadingAvailability, setIsLoadingAvailability] = useState(false);
  const [availabilityError, setAvailabilityError] = useState<string | null>(null);
  const [categoryAvailability, setCategoryAvailability] = useState<CategoryAvailabilityItem[]>([]);
  const [suburbAvailability, setSuburbAvailability] = useState<SuburbAvailabilityItem[]>([]);

  useEffect(() => {
    let isActive = true;

    async function loadCategories() {
      try {
        const response = await getCategories(1, 50);
        if (!isActive) {
          return;
        }

        setCategories(response.data.items);
      } catch (loadError) {
        if (!isActive) {
          return;
        }

        if (loadError instanceof APIClientError) {
          setError(loadError.message);
        } else {
          setError("Unable to load categories.");
        }
      } finally {
        if (isActive) {
          setIsLoading(false);
        }
      }
    }

    loadCategories();
    return () => {
      isActive = false;
    };
  }, []);

  useEffect(() => {
    let isActive = true;

    async function loadAvailability() {
      if (!availabilityHeatmapEnabled) {
        setCategoryAvailability([]);
        setSuburbAvailability([]);
        setAvailabilityError(null);
        setIsLoadingAvailability(false);
        return;
      }

      const suburb = availabilitySuburb.trim();
      const postcode = availabilityPostcode.trim();
      const category = selectedCategory.trim();
      if (suburb === "" && postcode === "" && category === "") {
        setCategoryAvailability([]);
        setSuburbAvailability([]);
        setIsLoadingAvailability(false);
        setAvailabilityError(null);
        return;
      }

      setIsLoadingAvailability(true);
      setAvailabilityError(null);

      try {
        const [categoryResponse, suburbResponse] = await Promise.all([
          getCategoryAvailability({
            suburb: suburb || undefined,
            postcode: postcode || undefined,
            limit: 8,
          }),
          getSuburbAvailability({
            category: category || undefined,
            limit: 8,
          }),
        ]);
        if (!isActive) {
          return;
        }

        setCategoryAvailability(
          categoryResponse.data.enabled ? categoryResponse.data.items : []
        );
        setSuburbAvailability(suburbResponse.data.enabled ? suburbResponse.data.items : []);
      } catch (loadError) {
        if (!isActive) {
          return;
        }
        if (loadError instanceof APIClientError) {
          setAvailabilityError(loadError.message);
        } else {
          setAvailabilityError("Failed to load availability signals.");
        }
        setCategoryAvailability([]);
        setSuburbAvailability([]);
      } finally {
        if (isActive) {
          setIsLoadingAvailability(false);
        }
      }
    }

    void loadAvailability();
    return () => {
      isActive = false;
    };
  }, [
    availabilityHeatmapEnabled,
    availabilityPostcode,
    availabilitySuburb,
    selectedCategory,
  ]);

  return (
    <PageContainer className="space-y-6">
      <PageHeader
        title="Categories"
        description="Browse service categories available in TradieConnect."
      />

      {isLoading ? <PageLoadingIndicator label="Loading categories..." /> : null}

      {error ? <ErrorMessage message={error} /> : null}

      {availabilityHeatmapEnabled ? (
        <Card className="border-border/80 bg-card/95">
          <CardHeader>
            <CardTitle className="text-lg">Availability heatmap</CardTitle>
          </CardHeader>
          <CardContent className="space-y-4">
            <p className="text-sm text-muted-foreground">
              Check category and suburb availability signals before posting a job.
            </p>
            <div className="grid gap-3 md:grid-cols-3">
              <label className="space-y-1 text-sm">
                <span className="font-medium">Suburb</span>
                <Input
                  value={availabilitySuburb}
                  onChange={(event) => setAvailabilitySuburb(event.target.value)}
                  placeholder="Wollongong"
                />
              </label>
              <label className="space-y-1 text-sm">
                <span className="font-medium">Postcode</span>
                <Input
                  value={availabilityPostcode}
                  onChange={(event) => setAvailabilityPostcode(event.target.value)}
                  placeholder="2500"
                />
              </label>
              <label className="space-y-1 text-sm">
                <span className="font-medium">Category focus</span>
                <select
                  value={selectedCategory}
                  onChange={(event) => setSelectedCategory(event.target.value)}
                  className="flex h-11 w-full rounded-xl border border-input bg-background px-3 py-1 text-sm shadow-sm outline-none focus-visible:border-primary focus-visible:ring-2 focus-visible:ring-primary/20"
                >
                  <option value="">All categories</option>
                  {categories.map((category) => (
                    <option key={category.id} value={category.slug}>
                      {category.name}
                    </option>
                  ))}
                </select>
              </label>
            </div>
            <div className="flex flex-wrap gap-2">
              <Button
                type="button"
                variant="outline"
                onClick={() => {
                  setAvailabilitySuburb("");
                  setAvailabilityPostcode("2500");
                  setSelectedCategory("");
                }}
              >
                Reset availability filters
              </Button>
            </div>
            {availabilityError ? <ErrorMessage message={availabilityError} /> : null}
            {isLoadingAvailability ? (
              <PageLoadingIndicator label="Loading availability heatmap..." />
            ) : null}
            {!isLoadingAvailability && categoryAvailability.length > 0 ? (
              <CategoryAvailabilityMap
                title="Category availability for this location"
                description="Signals combine tradie supply and recent marketplace activity."
                items={categoryAvailability}
                locationLabel={`${availabilitySuburb || "Selected suburb"} ${availabilityPostcode}`.trim()}
              />
            ) : null}
            {!isLoadingAvailability && suburbAvailability.length > 0 ? (
              <SuburbAvailabilityMap
                title="Suburb availability snapshot"
                description={
                  selectedCategory
                    ? `Suburb-level availability for ${selectedCategory}.`
                    : "Suburb-level availability across marketplace categories."
                }
                items={suburbAvailability}
              />
            ) : null}
          </CardContent>
        </Card>
      ) : null}

      {!isLoading && !error && categories.length === 0 ? (
        <EmptyStateCard
          title="No categories available"
          description="No service categories are available right now. Please check again shortly."
        />
      ) : null}

      {isLoading ? (
        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {Array.from({ length: 6 }).map((_, index) => (
            <CardSkeleton key={index} lines={2} />
          ))}
        </div>
      ) : categories.length > 0 ? (
        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {categories.map((category) => (
            <Card key={category.id}>
              <CardHeader>
                <CardTitle className="text-lg">{category.name}</CardTitle>
              </CardHeader>
              <CardContent>
                <p className="text-sm text-muted-foreground">
                  {category.description || "No description provided yet."}
                </p>
              </CardContent>
            </Card>
          ))}
        </div>
      ) : null}
    </PageContainer>
  );
}
