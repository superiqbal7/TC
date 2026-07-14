"use client";

import { useCallback, useEffect, useState } from "react";

import { AdminTableToolbar } from "@/components/admin/admin-table-toolbar";
import { EmptyStateCard } from "@/components/feedback/empty-state-card";
import { ErrorMessage } from "@/components/feedback/error-message";
import { PageLoadingIndicator, TableRowSkeleton } from "@/components/feedback/loading-skeleton";
import { PageHeader } from "@/components/layout/page-header";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { useAuth } from "@/hooks/use-auth";
import { APIClientError } from "@/lib/api/client";
import { getAdminUsers, type AdminUser } from "@/lib/api/admin";

const roleOptions: Array<{ label: string; value: "all" | "customer" | "tradie" | "admin" }> = [
  { label: "All", value: "all" },
  { label: "Customer", value: "customer" },
  { label: "Tradie", value: "tradie" },
  { label: "Admin", value: "admin" },
];

export default function AdminUsersPage() {
  const { session } = useAuth();
  const token = session?.token;

  const [users, setUsers] = useState<AdminUser[]>([]);
  const [selectedRole, setSelectedRole] = useState<(typeof roleOptions)[number]["value"]>("all");
  const [isLoading, setIsLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const loadUsers = useCallback(async () => {
    if (!token) {
      return;
    }
    const authToken = token;

    setIsLoading(true);
    setError(null);
    try {
      const response = await getAdminUsers(
        authToken,
        selectedRole === "all" ? undefined : selectedRole,
        1,
        100
      );
      setUsers(response.data.items);
    } catch (loadError) {
      if (loadError instanceof APIClientError) {
        setError(loadError.message);
      } else {
        setError("Failed to load users.");
      }
    } finally {
      setIsLoading(false);
    }
  }, [selectedRole, token]);

  useEffect(() => {
    loadUsers();
  }, [loadUsers]);

  return (
    <div className="space-y-6">
      <PageHeader
        title="Users"
        description="View user accounts and role distribution across the marketplace."
      />

      {error ? <ErrorMessage message={error} onRetry={loadUsers} /> : null}

      <Card>
        <CardHeader>
          <CardTitle>User Directory</CardTitle>
        </CardHeader>
        <CardContent className="space-y-4">
          <AdminTableToolbar
            title="Filter users"
            description="Filter by role for faster moderation and support."
            controls={
              <select
                className="h-9 rounded-md border border-input bg-background px-3 text-sm"
                value={selectedRole}
                onChange={(event) =>
                  setSelectedRole(event.target.value as (typeof roleOptions)[number]["value"])
                }
              >
                {roleOptions.map((option) => (
                  <option key={option.value} value={option.value}>
                    {option.label}
                  </option>
                ))}
              </select>
            }
          />

          {isLoading ? <PageLoadingIndicator label="Loading users..." /> : null}

          {!isLoading && users.length === 0 ? (
            <EmptyStateCard
              title="No users found"
              description="No user accounts match the selected role filter."
            />
          ) : null}

          {isLoading ? <TableRowSkeleton rows={6} cols={3} /> : null}

          {users.length > 0 && !isLoading ? (
            <div className="overflow-x-auto rounded-xl border border-border">
              <table className="min-w-full divide-y divide-border text-sm">
                <thead className="bg-muted/40">
                  <tr>
                    <th className="px-4 py-2.5 text-left font-semibold">Email</th>
                    <th className="px-4 py-2.5 text-left font-semibold">Role</th>
                    <th className="px-4 py-2.5 text-left font-semibold">Created</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-border bg-card">
                  {users.map((user) => (
                    <tr key={user.id} className="transition-colors hover:bg-muted/35">
                      <td className="px-4 py-3 font-medium">{user.email}</td>
                      <td className="px-4 py-3 capitalize">{user.role}</td>
                      <td className="px-4 py-3 text-muted-foreground">
                        {new Date(user.created_at).toLocaleDateString()}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          ) : null}
        </CardContent>
      </Card>
    </div>
  );
}
