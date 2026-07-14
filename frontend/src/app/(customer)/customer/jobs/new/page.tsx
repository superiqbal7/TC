"use client";

import { useRouter } from "next/navigation";
import { useEffect, useState } from "react";

import { ErrorMessage } from "@/components/feedback/error-message";
import { CardSkeleton, PageLoadingIndicator } from "@/components/feedback/loading-skeleton";
import { AnalysisLoadingState } from "@/components/imagediagnosis/analysis-loading-state";
import { DiagnosisResultCard } from "@/components/imagediagnosis/diagnosis-result-card";
import { JobImageUploader } from "@/components/imagediagnosis/job-image-uploader";
import { JobForm, type JobFormSubmitPayload } from "@/components/jobs/job-form";
import { PageHeader } from "@/components/layout/page-header";
import { Card, CardContent } from "@/components/ui/card";
import { useAuth } from "@/hooks/use-auth";
import { getCategories, type Category } from "@/lib/api/categories";
import { APIClientError } from "@/lib/api/client";
import { useFeatureFlag } from "@/lib/feature-flags";
import { diagnoseJobImage, type ImageDiagnosisResponse } from "@/lib/api/imagediagnosis";
import { createJob, type CreateJobInput } from "@/lib/api/jobs";

export default function NewCustomerJobPage() {
  const { session } = useAuth();
  const authToken = session?.token;
  const router = useRouter();
  const photoDiagnosisEnabled = useFeatureFlag("job_photo_ai_diagnosis", false);

  const [categories, setCategories] = useState<Category[]>([]);
  const [isLoading, setIsLoading] = useState(true);
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [isAnalyzingPhoto, setIsAnalyzingPhoto] = useState(false);
  const [photoDiagnosis, setPhotoDiagnosis] = useState<ImageDiagnosisResponse | null>(null);
  const [photoDiagnosisError, setPhotoDiagnosisError] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let isActive = true;

    async function loadCategories() {
      setIsLoading(true);
      setError(null);

      try {
        const response = await getCategories(1, 100);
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
          setError("Failed to load categories.");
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

  const submit = async (values: JobFormSubmitPayload) => {
    if (!authToken) {
      setError("You must be logged in to create jobs.");
      return;
    }

    setIsSubmitting(true);
    setError(null);

    try {
      const createPayload: CreateJobInput = {
        title: values.title,
        description: values.description,
        category_id: values.category_id,
        urgency: values.urgency,
        preferred_time: values.preferred_time,
        suburb: values.suburb,
        postcode: values.postcode,
        budget_min: values.budget_min,
        budget_max: values.budget_max,
        property_type: values.property_type,
      };

      const created = await createJob(createPayload, authToken);
      router.push(`/customer/jobs/${created.data.id}`);
    } catch (submitError) {
      if (submitError instanceof APIClientError) {
        setError(submitError.message);
      } else {
        setError("Failed to create job.");
      }
    } finally {
      setIsSubmitting(false);
    }
  };

  const uploadAndDiagnosePhoto = async (file: File) => {
    setIsAnalyzingPhoto(true);
    setPhotoDiagnosisError(null);

    try {
      const response = await diagnoseJobImage({ image: file });
      setPhotoDiagnosis(response.data);
    } catch (uploadError) {
      if (uploadError instanceof APIClientError) {
        setPhotoDiagnosisError(uploadError.message);
      } else {
        setPhotoDiagnosisError("Image analysis unavailable. Please continue manually.");
      }
    } finally {
      setIsAnalyzingPhoto(false);
    }
  };

  return (
    <div className="space-y-6">
      <PageHeader
        title="Create Job"
        description="Describe what you need so TradieConnect can match suitable providers."
      />

      {error ? <ErrorMessage message={error} /> : null}

      <Card>
        <CardContent className="space-y-4 pt-6">
          <h2 className="text-base font-semibold text-foreground">Photo diagnosis (optional)</h2>
          <p className="text-sm text-muted-foreground">
            Upload a photo to get advisory issue and tradie suggestions before submitting your job.
          </p>
          <JobImageUploader isUploading={isAnalyzingPhoto} onUpload={uploadAndDiagnosePhoto} />

          {!photoDiagnosisEnabled ? (
            <p className="rounded-lg border border-amber-300/50 bg-amber-50 px-3 py-2 text-xs text-amber-800 dark:border-amber-500/30 dark:bg-amber-500/10 dark:text-amber-200">
              AI diagnosis is currently disabled by admin. You can still post your job normally.
            </p>
          ) : null}

          {isAnalyzingPhoto ? <AnalysisLoadingState /> : null}
          {photoDiagnosis ? <DiagnosisResultCard result={photoDiagnosis} /> : null}
          {photoDiagnosisError ? <ErrorMessage message={photoDiagnosisError} /> : null}
        </CardContent>
      </Card>

      <Card>
        <CardContent className="pt-6">
          {isLoading ? (
            <>
              <PageLoadingIndicator label="Loading job form..." />
              <div className="mt-4">
                <CardSkeleton lines={5} />
              </div>
            </>
          ) : (
            <JobForm
              categories={categories}
              initialJob={null}
              isSubmitting={isSubmitting}
              submitLabel="Create job"
              onSubmit={submit}
            />
          )}
        </CardContent>
      </Card>
    </div>
  );
}
