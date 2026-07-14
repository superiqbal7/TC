"use client";

import { useEffect, useMemo, useState } from "react";

import { MaintenanceDashboard } from "@/components/maintenance/maintenance-dashboard";
import { EmptyStateCard } from "@/components/feedback/empty-state-card";
import { ErrorMessage, InlineFormError } from "@/components/feedback/error-message";
import { CardSkeleton, PageLoadingIndicator } from "@/components/feedback/loading-skeleton";
import { PageHeader } from "@/components/layout/page-header";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { useAuth } from "@/hooks/use-auth";
import { APIClientError } from "@/lib/api/client";
import {
  completeMaintenanceTask,
  createProperty,
  generateMaintenancePlan,
  getMaintenanceTasks,
  getProperties,
  type MaintenanceTask,
  type PropertyType,
  type PropertyProfile,
} from "@/lib/api/maintenance";
import { useFeatureFlag } from "@/lib/feature-flags";

const propertyTypeOptions: Array<{ value: PropertyType; label: string }> = [
  { value: "house", label: "House" },
  { value: "apartment", label: "Apartment" },
  { value: "townhouse", label: "Townhouse" },
  { value: "commercial", label: "Commercial" },
  { value: "other", label: "Other" },
];

interface PropertyFormState {
  propertyType: PropertyType;
  bedrooms: string;
  bathrooms: string;
  yearBuilt: string;
  location: string;
}

const defaultPropertyForm: PropertyFormState = {
  propertyType: "house",
  bedrooms: "3",
  bathrooms: "2",
  yearBuilt: "",
  location: "",
};

export default function CustomerHomeMaintenancePage() {
  const { session } = useAuth();
  const authToken = session?.token;
  const maintenancePlannerEnabled = useFeatureFlag("ai_maintenance_planner", false);

  const [properties, setProperties] = useState<PropertyProfile[]>([]);
  const [selectedPropertyID, setSelectedPropertyID] = useState<string>("");
  const [tasks, setTasks] = useState<MaintenanceTask[]>([]);
  const [form, setForm] = useState<PropertyFormState>(defaultPropertyForm);
  const [isLoading, setIsLoading] = useState(true);
  const [isCreatingProperty, setIsCreatingProperty] = useState(false);
  const [isGeneratingPlan, setIsGeneratingPlan] = useState(false);
  const [completingTaskID, setCompletingTaskID] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [formError, setFormError] = useState<string | null>(null);

  const selectedProperty = useMemo(
    () => properties.find((property) => property.id === selectedPropertyID) ?? null,
    [properties, selectedPropertyID]
  );

  useEffect(() => {
    if (!authToken || !maintenancePlannerEnabled) {
      setIsLoading(false);
      return;
    }

    let isActive = true;
    const token = authToken;

    async function loadInitialData() {
      setIsLoading(true);
      setError(null);
      try {
        const propertiesResponse = await getProperties(token);
        if (!isActive) {
          return;
        }

        const loadedProperties = propertiesResponse.data.items;
        setProperties(loadedProperties);

        if (loadedProperties.length > 0) {
          const propertyID = loadedProperties[0].id;
          setSelectedPropertyID(propertyID);
          const tasksResponse = await getMaintenanceTasks(propertyID, token);
          if (!isActive) {
            return;
          }
          setTasks(tasksResponse.data.items);
        } else {
          setSelectedPropertyID("");
          setTasks([]);
        }
      } catch (loadError) {
        if (!isActive) {
          return;
        }
        if (loadError instanceof APIClientError) {
          setError(loadError.message);
        } else {
          setError("Failed to load maintenance planner data.");
        }
      } finally {
        if (isActive) {
          setIsLoading(false);
        }
      }
    }

    void loadInitialData();
    return () => {
      isActive = false;
    };
  }, [authToken, maintenancePlannerEnabled]);

  const handleCreateProperty = async () => {
    if (!authToken) {
      return;
    }
    setFormError(null);
    setError(null);

    const bedrooms = Number(form.bedrooms);
    const bathrooms = Number(form.bathrooms);
    if (!Number.isInteger(bedrooms) || bedrooms < 0) {
      setFormError("Bedrooms must be a non-negative whole number.");
      return;
    }
    if (!Number.isInteger(bathrooms) || bathrooms < 0) {
      setFormError("Bathrooms must be a non-negative whole number.");
      return;
    }

    if (form.location.trim().length < 2) {
      setFormError("Location is required.");
      return;
    }

    let yearBuilt: number | undefined;
    if (form.yearBuilt.trim() !== "") {
      yearBuilt = Number(form.yearBuilt);
      if (!Number.isInteger(yearBuilt)) {
        setFormError("Year built must be a valid year.");
        return;
      }
    }

    setIsCreatingProperty(true);
    try {
      const response = await createProperty(
        {
          property_type: form.propertyType,
          bedrooms,
          bathrooms,
          year_built: yearBuilt,
          location: form.location.trim(),
        },
        authToken
      );

      const created = response.data;
      setProperties((previous) => [created, ...previous]);
      setSelectedPropertyID(created.id);
      setTasks([]);
      setForm(defaultPropertyForm);
    } catch (createError) {
      if (createError instanceof APIClientError) {
        setFormError(createError.message);
      } else {
        setFormError("Failed to create property profile.");
      }
    } finally {
      setIsCreatingProperty(false);
    }
  };

  const handleGeneratePlan = async () => {
    if (!authToken || !selectedPropertyID) {
      return;
    }
    setIsGeneratingPlan(true);
    setError(null);
    try {
      const response = await generateMaintenancePlan(selectedPropertyID, authToken);
      setTasks(response.data.tasks);
    } catch (planError) {
      if (planError instanceof APIClientError) {
        setError(planError.message);
      } else {
        setError("Unable to generate maintenance plan right now.");
      }
    } finally {
      setIsGeneratingPlan(false);
    }
  };

  const handleLoadTasks = async (propertyID: string) => {
    if (!authToken) {
      return;
    }
    setSelectedPropertyID(propertyID);
    setError(null);
    try {
      const response = await getMaintenanceTasks(propertyID, authToken);
      setTasks(response.data.items);
    } catch (loadError) {
      if (loadError instanceof APIClientError) {
        setError(loadError.message);
      } else {
        setError("Unable to load maintenance tasks.");
      }
      setTasks([]);
    }
  };

  const handleCompleteTask = async (taskID: string) => {
    if (!authToken) {
      return;
    }
    setCompletingTaskID(taskID);
    setError(null);
    try {
      const response = await completeMaintenanceTask(taskID, authToken);
      setTasks((previous) =>
        previous.map((task) => (task.id === taskID ? response.data.task : task))
      );
    } catch (completeError) {
      if (completeError instanceof APIClientError) {
        setError(completeError.message);
      } else {
        setError("Unable to complete maintenance task.");
      }
    } finally {
      setCompletingTaskID(null);
    }
  };

  if (!maintenancePlannerEnabled) {
    return (
      <div className="space-y-6">
        <PageHeader
          title="Home Maintenance Planner"
          description="Proactive maintenance planning for your property."
        />
        <EmptyStateCard
          title="Maintenance planner is disabled"
          description="This feature is currently disabled by admin. You can still post jobs manually from your jobs dashboard."
          ctaLabel="Go to jobs"
          ctaHref="/customer/jobs"
        />
      </div>
    );
  }

  return (
    <div className="space-y-6">
      <PageHeader
        title="Home Maintenance"
        description="Create a property profile and generate a proactive maintenance plan."
      />

      {error ? <ErrorMessage message={error} /> : null}

      {isLoading ? (
        <>
          <PageLoadingIndicator label="Loading maintenance planner..." />
          <CardSkeleton lines={4} />
        </>
      ) : null}

      {!isLoading ? (
        <>
          <Card>
            <CardHeader>
              <CardTitle className="text-lg">Property Profile</CardTitle>
            </CardHeader>
            <CardContent className="space-y-4">
              <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-5">
                <label className="space-y-1 text-sm">
                  <span className="font-medium">Property type</span>
                  <select
                    value={form.propertyType}
                    onChange={(event) =>
                      setForm((previous) => ({
                        ...previous,
                        propertyType: event.target.value as PropertyType,
                      }))
                    }
                    className="flex h-11 w-full rounded-xl border border-input bg-background px-3 py-1 text-sm shadow-sm outline-none focus-visible:border-primary focus-visible:ring-2 focus-visible:ring-primary/20"
                  >
                    {propertyTypeOptions.map((option) => (
                      <option key={option.value} value={option.value}>
                        {option.label}
                      </option>
                    ))}
                  </select>
                </label>
                <label className="space-y-1 text-sm">
                  <span className="font-medium">Bedrooms</span>
                  <Input
                    inputMode="numeric"
                    value={form.bedrooms}
                    onChange={(event) =>
                      setForm((previous) => ({ ...previous, bedrooms: event.target.value }))
                    }
                  />
                </label>
                <label className="space-y-1 text-sm">
                  <span className="font-medium">Bathrooms</span>
                  <Input
                    inputMode="numeric"
                    value={form.bathrooms}
                    onChange={(event) =>
                      setForm((previous) => ({ ...previous, bathrooms: event.target.value }))
                    }
                  />
                </label>
                <label className="space-y-1 text-sm">
                  <span className="font-medium">Year built</span>
                  <Input
                    inputMode="numeric"
                    value={form.yearBuilt}
                    onChange={(event) =>
                      setForm((previous) => ({ ...previous, yearBuilt: event.target.value }))
                    }
                    placeholder="1998"
                  />
                </label>
                <label className="space-y-1 text-sm lg:col-span-1">
                  <span className="font-medium">Location</span>
                  <Input
                    value={form.location}
                    onChange={(event) =>
                      setForm((previous) => ({ ...previous, location: event.target.value }))
                    }
                    placeholder="Wollongong NSW 2500"
                  />
                </label>
              </div>
              <InlineFormError message={formError} />
              <div className="flex flex-wrap gap-2">
                <Button
                  type="button"
                  onClick={handleCreateProperty}
                  disabled={isCreatingProperty}
                >
                  {isCreatingProperty ? "Saving..." : "Add property"}
                </Button>
              </div>
            </CardContent>
          </Card>

          {properties.length > 0 ? (
            <Card>
              <CardHeader>
                <CardTitle className="text-lg">Select Property</CardTitle>
              </CardHeader>
              <CardContent className="space-y-4">
                <div className="grid gap-3 md:grid-cols-[1fr_auto_auto]">
                  <select
                    value={selectedPropertyID}
                    onChange={(event) => void handleLoadTasks(event.target.value)}
                    className="flex h-11 w-full rounded-xl border border-input bg-background px-3 py-1 text-sm shadow-sm outline-none focus-visible:border-primary focus-visible:ring-2 focus-visible:ring-primary/20"
                  >
                    {properties.map((property) => (
                      <option key={property.id} value={property.id}>
                        {property.property_type} · {property.location}
                      </option>
                    ))}
                  </select>
                  <Button
                    type="button"
                    onClick={handleGeneratePlan}
                    disabled={isGeneratingPlan || !selectedPropertyID}
                  >
                    {isGeneratingPlan ? "Generating..." : "Generate maintenance plan"}
                  </Button>
                  <Button
                    type="button"
                    variant="outline"
                    onClick={() => selectedPropertyID && void handleLoadTasks(selectedPropertyID)}
                    disabled={!selectedPropertyID}
                  >
                    Refresh tasks
                  </Button>
                </div>
              </CardContent>
            </Card>
          ) : null}

          {selectedProperty ? (
            <MaintenanceDashboard
              property={selectedProperty}
              tasks={tasks}
              onCompleteTask={handleCompleteTask}
              completingTaskID={completingTaskID}
            />
          ) : (
            <EmptyStateCard
              title="No property selected"
              description="Add your property profile to generate a maintenance timeline."
            />
          )}
        </>
      ) : null}
    </div>
  );
}
