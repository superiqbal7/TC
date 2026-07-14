"use client";

import { useCallback, useEffect, useState } from "react";

import { AdminTableToolbar } from "@/components/admin/admin-table-toolbar";
import { TradieModerationTable } from "@/components/admin/tradie-moderation-table";
import { EmptyStateCard } from "@/components/feedback/empty-state-card";
import { ErrorMessage } from "@/components/feedback/error-message";
import { PageLoadingIndicator, TableRowSkeleton } from "@/components/feedback/loading-skeleton";
import { PageHeader } from "@/components/layout/page-header";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { useAuth } from "@/hooks/use-auth";
import { APIClientError } from "@/lib/api/client";
import {
  featureTradie,
  getAdminTradies,
  rejectTradie,
  unfeatureTradie,
  verifyTradie,
  type AdminTradie,
} from "@/lib/api/admin";

export default function AdminTradiesPage() {
  const { session } = useAuth();
  const token = session?.token;

  const [tradies, setTradies] = useState<AdminTradie[]>([]);
  const [isLoading, setIsLoading] = useState(true);
  const [actingTradieID, setActingTradieID] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);

  const loadTradies = useCallback(async () => {
    if (!token) {
      return;
    }
    const authToken = token;

    setIsLoading(true);
    setError(null);
    try {
      const response = await getAdminTradies(authToken, 1, 200);
      setTradies(response.data.items);
    } catch (loadError) {
      if (loadError instanceof APIClientError) {
        setError(loadError.message);
      } else {
        setError("Failed to load tradie moderation queue.");
      }
    } finally {
      setIsLoading(false);
    }
  }, [token]);

  useEffect(() => {
    loadTradies();
  }, [loadTradies]);

  const runTradieAction = async (
    tradieID: string,
    action: "verify" | "reject" | "feature" | "unfeature"
  ) => {
    if (!token) {
      setError("You must be logged in as admin to moderate tradies.");
      return;
    }

    setActingTradieID(tradieID);
    setError(null);
    try {
      if (action === "verify") {
        await verifyTradie(tradieID, token);
      } else if (action === "reject") {
        await rejectTradie(tradieID, token);
      } else if (action === "feature") {
        await featureTradie(tradieID, token);
      } else {
        await unfeatureTradie(tradieID, token);
      }
      await loadTradies();
    } catch (actionError) {
      if (actionError instanceof APIClientError) {
        setError(actionError.message);
      } else {
        setError("Failed to run tradie moderation action.");
      }
    } finally {
      setActingTradieID(null);
    }
  };

  return (
    <div className="space-y-6">
      <PageHeader
        title="Tradie Moderation"
        description="Verify providers and control featured listing visibility."
      />

      {error ? <ErrorMessage message={error} onRetry={loadTradies} /> : null}

      <Card>
        <CardHeader>
          <CardTitle>Tradie Governance Queue</CardTitle>
        </CardHeader>
        <CardContent className="space-y-4">
          <AdminTableToolbar
            title="Verification and featuring"
            description="Use these controls to maintain trust and listing quality."
          />

          {isLoading ? <PageLoadingIndicator label="Loading moderation queue..." /> : null}

          {!isLoading && tradies.length === 0 ? (
            <EmptyStateCard
              title="No tradie profiles in queue"
              description="There are currently no tradie profiles requiring moderation actions."
            />
          ) : null}

          {isLoading ? <TableRowSkeleton rows={5} cols={6} /> : null}

          {tradies.length > 0 && !isLoading ? (
            <TradieModerationTable
              tradies={tradies}
              actingTradieID={actingTradieID}
              onVerify={(id) => runTradieAction(id, "verify")}
              onReject={(id) => runTradieAction(id, "reject")}
              onFeature={(id) => runTradieAction(id, "feature")}
              onUnfeature={(id) => runTradieAction(id, "unfeature")}
            />
          ) : null}
        </CardContent>
      </Card>
    </div>
  );
}
