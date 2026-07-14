"use client";

import { useEffect, useState } from "react";

import { CustomerProfileForm } from "@/components/customers/customer-profile-form";
import { ErrorMessage } from "@/components/feedback/error-message";
import { CardSkeleton, PageLoadingIndicator } from "@/components/feedback/loading-skeleton";
import { PageHeader } from "@/components/layout/page-header";
import { Card, CardContent } from "@/components/ui/card";
import { useAuth } from "@/hooks/use-auth";
import { APIClientError } from "@/lib/api/client";
import {
  createCustomerProfile,
  getCustomerProfile,
  updateCustomerProfile,
  type CustomerProfile,
  type UpsertCustomerProfileInput,
} from "@/lib/api/customers";

export default function CustomerProfilePage() {
  const { session } = useAuth();
  const authToken = session?.token;

  const [profile, setProfile] = useState<CustomerProfile | null>(null);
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

    async function loadProfile() {
      setIsLoading(true);
      setError(null);

      try {
        const response = await getCustomerProfile(token);
        if (!isActive) {
          return;
        }
        setProfile(response.data);
      } catch (loadError) {
        if (!isActive) {
          return;
        }

        if (loadError instanceof APIClientError && loadError.status === 404) {
          setProfile(null);
          return;
        }

        if (loadError instanceof APIClientError) {
          setError(loadError.message);
        } else {
          setError("Failed to load customer profile.");
        }
      } finally {
        if (isActive) {
          setIsLoading(false);
        }
      }
    }

    loadProfile();

    return () => {
      isActive = false;
    };
  }, [authToken]);

  const submitProfile = async (values: UpsertCustomerProfileInput) => {
    if (!authToken) {
      setError("You must be logged in to save customer profile data.");
      return;
    }
    const token = authToken;

    setIsSubmitting(true);
    setError(null);
    setSuccessMessage(null);

    try {
      const response = profile
        ? await updateCustomerProfile(values, token)
        : await createCustomerProfile(values, token);

      setProfile(response.data);
      setSuccessMessage(profile ? "Profile updated successfully." : "Profile created successfully.");
    } catch (submitError) {
      if (submitError instanceof APIClientError) {
        setError(submitError.message);
      } else {
        setError("Failed to save customer profile.");
      }
    } finally {
      setIsSubmitting(false);
    }
  };

  return (
    <div className="space-y-6">
      <PageHeader
        title="Customer Profile"
        description="Set your personal contact and location details for upcoming job flows."
      />

      {error ? <ErrorMessage message={error} /> : null}
      {successMessage ? <p className="text-sm text-emerald-600">{successMessage}</p> : null}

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
            <CustomerProfileForm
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
