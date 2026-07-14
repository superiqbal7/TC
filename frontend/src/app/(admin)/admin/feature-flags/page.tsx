"use client";

import { useCallback, useEffect, useMemo, useState } from "react";

import { EmptyStateCard } from "@/components/feedback/empty-state-card";
import { ErrorMessage } from "@/components/feedback/error-message";
import { PageLoadingIndicator } from "@/components/feedback/loading-skeleton";
import { PageHeader } from "@/components/layout/page-header";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { useAuth } from "@/hooks/use-auth";
import { APIClientError } from "@/lib/api/client";
import {
  getAdminFeatureFlags,
  updateAdminFeatureFlag,
  type FeatureFlag,
} from "@/lib/api/admin";

export default function AdminFeatureFlagsPage() {
  const { session } = useAuth();
  const token = session?.token;

  const [flags, setFlags] = useState<FeatureFlag[]>([]);
  const [isLoading, setIsLoading] = useState(true);
  const [updatingKey, setUpdatingKey] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);

  const sortedFlags = useMemo(
    () => [...flags].sort((a, b) => a.name.localeCompare(b.name)),
    [flags]
  );

  const loadFlags = useCallback(async () => {
    if (!token) {
      return;
    }

    setIsLoading(true);
    setError(null);

    try {
      const response = await getAdminFeatureFlags(token);
      setFlags(response.data.items);
    } catch (loadError) {
      if (loadError instanceof APIClientError) {
        setError(loadError.message);
      } else if (loadError instanceof Error) {
        setError(loadError.message);
      } else {
        setError("Failed to load feature flags.");
      }
    } finally {
      setIsLoading(false);
    }
  }, [token]);

  useEffect(() => {
    void loadFlags();
  }, [loadFlags]);

  const toggleFlag = async (flag: FeatureFlag, nextState: boolean) => {
    if (!token) {
      setError("You must be logged in as admin to update feature flags.");
      return;
    }

    setUpdatingKey(flag.key);
    setError(null);

    try {
      const response = await updateAdminFeatureFlag(
        flag.key,
        {
          is_enabled: nextState,
          config_json: flag.config_json,
        },
        token
      );

      setFlags((previous) =>
        previous.map((item) => (item.key === flag.key ? response.data : item))
      );
    } catch (updateError) {
      if (updateError instanceof APIClientError) {
        setError(updateError.message);
      } else {
        setError("Failed to update feature flag.");
      }
    } finally {
      setUpdatingKey(null);
    }
  };

  return (
    <div className="space-y-6">
      <PageHeader
        title="Feature Flags"
        description="Control advanced and optional capabilities without redeploying the platform."
      />

      {error ? <ErrorMessage message={error} onRetry={loadFlags} /> : null}

      <Card>
        <CardHeader>
          <CardTitle>Feature Controls</CardTitle>
        </CardHeader>
        <CardContent className="space-y-4">
          {isLoading ? <PageLoadingIndicator label="Loading feature flags..." /> : null}

          {!isLoading && sortedFlags.length === 0 ? (
            <EmptyStateCard
              title="No feature flags configured"
              description="Run the feature flag migration and seed to initialize controls."
            />
          ) : null}

          <div className="space-y-3">
            {sortedFlags.map((flag) => {
              const isUpdating = updatingKey === flag.key;
              return (
                <div
                  key={flag.key}
                  className="rounded-xl border border-border bg-card p-4 shadow-[var(--soft-shadow)]"
                >
                  <div className="flex flex-wrap items-start justify-between gap-3">
                    <div className="space-y-1">
                      <p className="text-base font-semibold text-foreground">{flag.name}</p>
                      <p className="text-sm text-muted-foreground">{flag.description}</p>
                      <div className="flex flex-wrap items-center gap-2 pt-1">
                        <span className="rounded-full border border-border px-2 py-0.5 text-xs text-foreground">
                          {flag.key}
                        </span>
                        <span
                          className={`rounded-full px-2 py-0.5 text-xs ${
                            flag.is_enabled
                              ? "bg-emerald-600/15 text-emerald-700 dark:text-emerald-300"
                              : "bg-muted text-muted-foreground"
                          }`}
                        >
                          {flag.is_enabled ? "Enabled" : "Disabled"}
                        </span>
                        <span className="rounded-full border border-border px-2 py-0.5 text-xs text-foreground">
                          Scope: {flag.scope}
                        </span>
                      </div>
                    </div>

                    <div className="flex items-center gap-2">
                      <label className="inline-flex items-center gap-2 text-sm text-foreground">
                        <input
                          type="checkbox"
                          checked={flag.is_enabled}
                          disabled={isUpdating}
                          onChange={(event) => toggleFlag(flag, event.target.checked)}
                          aria-label={`Toggle ${flag.name}`}
                          className="size-4 rounded border-border accent-primary"
                        />
                        Toggle
                      </label>
                      <Button
                        type="button"
                        size="sm"
                        variant="outline"
                        disabled={isUpdating}
                        onClick={() => toggleFlag(flag, !flag.is_enabled)}
                      >
                        {isUpdating ? "Saving..." : flag.is_enabled ? "Disable" : "Enable"}
                      </Button>
                    </div>
                  </div>

                  <details className="mt-3 rounded-lg border border-border/70 bg-muted/30 p-3 text-xs">
                    <summary className="cursor-pointer font-semibold text-foreground">
                      Config preview
                    </summary>
                    <pre className="mt-2 overflow-x-auto whitespace-pre-wrap text-muted-foreground">
                      {JSON.stringify(flag.config_json ?? {}, null, 2)}
                    </pre>
                  </details>
                </div>
              );
            })}
          </div>
        </CardContent>
      </Card>
    </div>
  );
}
