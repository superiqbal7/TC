"use client";

import { useEffect, useState } from "react";

import { TradieProfileForm } from "@/components/tradies/tradie-profile-form";
import { ErrorMessage } from "@/components/feedback/error-message";
import { CardSkeleton, PageLoadingIndicator } from "@/components/feedback/loading-skeleton";
import { PageHeader } from "@/components/layout/page-header";
import { Card, CardContent } from "@/components/ui/card";
import { useAuth } from "@/hooks/use-auth";
import { getCategories, type Category } from "@/lib/api/categories";
import { APIClientError } from "@/lib/api/client";
import {
  createTradieProfile,
  getMyTradieProfile,
  updateTradieProfile,
  type TradieProfile,
  type UpsertTradieProfileInput,
} from "@/lib/api/tradies";

export default function TradieProfilePage() {
  const { session } = useAuth();
  const authToken = session?.token;

  const [categories, setCategories] = useState<Category[]>([]);
  const [profile, setProfile] = useState<TradieProfile | null>(null);
  const [isLoading, setIsLoading] = useState(true);
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [successMessage, setSuccessMessage] = useState<string | null>(null);

  useEffect(() => {
    if (!authToken) {
      return;
    }
    const token = authToken;

    let isActive = true;

    async function load() {
      setIsLoading(true);
      setError(null);

      try {
        const [categoriesResponse, profileResponse] = await Promise.all([
          getCategories(1, 100),
          getMyTradieProfile(token).catch((profileError) => {
            if (profileError instanceof APIClientError && profileError.status === 404) {
              return null;
            }
            throw profileError;
          }),
        ]);

        if (!isActive) {
          return;
        }

        setCategories(categoriesResponse.data.items);
        setProfile(profileResponse?.data ?? null);
      } catch (loadError) {
        if (!isActive) {
          return;
        }

        if (loadError instanceof APIClientError) {
          setError(loadError.message);
        } else {
          setError("Failed to load tradie onboarding data.");
        }
      } finally {
        if (isActive) {
          setIsLoading(false);
        }
      }
    }

    load();

    return () => {
      isActive = false;
    };
  }, [authToken]);

  const submitProfile = async (values: UpsertTradieProfileInput) => {
    if (!authToken) {
      setError("You must be logged in to save tradie profile data.");
      return;
    }
    const token = authToken;

    setIsSubmitting(true);
    setError(null);
    setSuccessMessage(null);

    try {
      const response = profile
        ? await updateTradieProfile(values, token)
        : await createTradieProfile(values, token);

      setProfile(response.data);
      setSuccessMessage(profile ? "Profile updated successfully." : "Profile created successfully.");
    } catch (submitError) {
      if (submitError instanceof APIClientError) {
        setError(submitError.message);
      } else {
        setError("Failed to save tradie profile.");
      }
    } finally {
      setIsSubmitting(false);
    }
  };

  return (
    <div className="space-y-6">
      <PageHeader
        title="Tradie Profile"
        description="Set your business details, categories, and service areas."
      />

      {error ? <ErrorMessage message={error} /> : null}
      {successMessage ? <p className="text-sm text-emerald-600">{successMessage}</p> : null}

      {profile ? (
        <Card>
          <CardContent className="pt-6">
            <div className="flex flex-wrap items-center gap-3 text-sm">
              <p>
                <span className="font-medium">Verification:</span>{" "}
                <span className="capitalize">{profile.verification_status}</span>
              </p>
              <p>
                <span className="font-medium">Listing:</span>{" "}
                {profile.is_featured ? "Featured" : "Standard"}
              </p>
            </div>
          </CardContent>
        </Card>
      ) : null}

      <Card>
        <CardContent className="pt-6">
          {isLoading ? (
            <>
              <PageLoadingIndicator label="Loading profile..." />
              <div className="mt-4">
                <CardSkeleton lines={4} />
              </div>
            </>
          ) : (
            <TradieProfileForm
              categories={categories}
              initialProfile={profile}
              isSubmitting={isSubmitting}
              onSubmit={submitProfile}
            />
          )}
        </CardContent>
      </Card>
    </div>
  );
}
