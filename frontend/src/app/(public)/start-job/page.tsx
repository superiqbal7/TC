"use client";

import {
  useEffect,
  useMemo,
  useState,
  type Dispatch,
  type SetStateAction,
} from "react";
import Link from "next/link";

import { AvailabilityIndicator } from "@/components/availability/availability-indicator";
import { CategoryAvailabilityMap } from "@/components/availability/availability-map";
import { FormField } from "@/components/forms/form-field";
import { AnalysisLoadingState } from "@/components/imagediagnosis/analysis-loading-state";
import { DiagnosisResultCard } from "@/components/imagediagnosis/diagnosis-result-card";
import { JobImageUploader } from "@/components/imagediagnosis/job-image-uploader";
import { JobTypeAutocompleteInput } from "@/components/forms/job-type-autocomplete-input";
import { LocationAutocompleteInput } from "@/components/forms/location-autocomplete-input";
import { InlineFormError } from "@/components/feedback/error-message";
import { MultiStepWizard } from "@/components/onboarding/multi-step-wizard";
import { SuccessStateCard } from "@/components/onboarding/success-state-card";
import { Button } from "@/components/ui/button";
import { Card, CardContent } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { useAuth } from "@/hooks/use-auth";
import { planJob, type JobPlanResponse } from "@/lib/api/ai";
import { getCategories, type Category } from "@/lib/api/categories";
import { APIClientError } from "@/lib/api/client";
import { createCustomerProfile, updateCustomerProfile } from "@/lib/api/customers";
import { useFeatureFlag } from "@/lib/feature-flags";
import { diagnoseJobImage, type ImageDiagnosisResponse } from "@/lib/api/imagediagnosis";
import {
  getAvailabilitySnapshot,
  getCategoryAvailability,
  type AvailabilitySnapshotResponse,
  type CategoryAvailabilityItem,
} from "@/lib/api/availability";
import { createJob, type Job, type JobPropertyType, type JobUrgency } from "@/lib/api/jobs";

const steps = [
  "Need",
  "Category",
  "Timing",
  "Property",
  "Details",
  "Photos",
  "Location",
  "Contact",
  "Confirm",
];

interface WizardState {
  serviceNeed: string;
  categoryId: string;
  urgency: JobUrgency | "";
  propertyType: JobPropertyType | "";
  title: string;
  description: string;
  preferredTime: string;
  budgetMin: string;
  budgetMax: string;
  locationQuery: string;
  suburb: string;
  postcode: string;
  stateCode: string;
  photoNote: string;
  firstName: string;
  lastName: string;
  phone: string;
  email: string;
  password: string;
  confirmPassword: string;
}

const initialState: WizardState = {
  serviceNeed: "",
  categoryId: "",
  urgency: "",
  propertyType: "",
  title: "",
  description: "",
  preferredTime: "",
  budgetMin: "",
  budgetMax: "",
  locationQuery: "",
  suburb: "",
  postcode: "",
  stateCode: "",
  photoNote: "",
  firstName: "",
  lastName: "",
  phone: "",
  email: "",
  password: "",
  confirmPassword: "",
};

const urgencyOptions: Array<{ value: JobUrgency; label: string; help: string }> = [
  { value: "urgent", label: "Urgent", help: "I need this as soon as possible." },
  {
    value: "within_week",
    label: "Within a week",
    help: "I can schedule this in the next 7 days.",
  },
  { value: "flexible", label: "Flexible", help: "Timing is flexible and negotiable." },
];

const propertyOptions: Array<{ value: JobPropertyType; label: string }> = [
  { value: "house", label: "House" },
  { value: "apartment", label: "Apartment" },
  { value: "commercial", label: "Commercial" },
  { value: "other", label: "Other" },
];

export default function StartJobPage() {
  const { register, login } = useAuth();
  const guestJobPostingEnabled = useFeatureFlag("guest_job_posting", true);
  const aiJobPlannerEnabled = useFeatureFlag("ai_job_planner", true);
  const photoDiagnosisEnabled = useFeatureFlag("job_photo_ai_diagnosis", false);
  const availabilityHeatmapEnabled = useFeatureFlag("tradie_availability_heatmap", false);

  const [currentStep, setCurrentStep] = useState(1);
  const [categories, setCategories] = useState<Category[]>([]);
  const [state, setState] = useState<WizardState>(initialState);
  const [draftJobID] = useState(createDraftJobID);
  const [categoryHintFromQuery, setCategoryHintFromQuery] = useState<string>("");
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [submitError, setSubmitError] = useState<string | null>(null);
  const [createdJob, setCreatedJob] = useState<Job | null>(null);
  const [isPlanning, setIsPlanning] = useState(false);
  const [plannerError, setPlannerError] = useState<string | null>(null);
  const [plannerResult, setPlannerResult] = useState<JobPlanResponse | null>(null);
  const [lastPlannedNeed, setLastPlannedNeed] = useState("");
  const [isAnalyzingPhoto, setIsAnalyzingPhoto] = useState(false);
  const [photoDiagnosisError, setPhotoDiagnosisError] = useState<string | null>(null);
  const [photoDiagnosis, setPhotoDiagnosis] = useState<ImageDiagnosisResponse | null>(null);
  const [categoryAvailability, setCategoryAvailability] = useState<CategoryAvailabilityItem[]>([]);
  const [availabilitySnapshot, setAvailabilitySnapshot] =
    useState<AvailabilitySnapshotResponse | null>(null);
  const [isLoadingAvailability, setIsLoadingAvailability] = useState(false);
  const [availabilityError, setAvailabilityError] = useState<string | null>(null);

  useEffect(() => {
    if (typeof window === "undefined") {
      return;
    }

    const params = new URLSearchParams(window.location.search);
    const need = params.get("need");
    const postcode = params.get("postcode");
    const suburb = params.get("suburb");
    const categoryHint = params.get("category_hint");

    if (!need && !postcode && !suburb) {
      return;
    }

    setState((previous) => ({
      ...previous,
      serviceNeed: need ?? previous.serviceNeed,
      postcode: postcode ?? previous.postcode,
      suburb: suburb ?? previous.suburb,
      locationQuery:
        suburb || postcode ? `${suburb ?? ""}${suburb && postcode ? ", " : ""}${postcode ?? ""}` : previous.locationQuery,
    }));
    if (categoryHint) {
      setCategoryHintFromQuery(categoryHint);
    }
  }, []);

  useEffect(() => {
    let isActive = true;
    async function loadCategories() {
      try {
        const response = await getCategories(1, 120);
        if (!isActive) {
          return;
        }
        setCategories(response.data.items);
      } catch {
        if (!isActive) {
          return;
        }
        setCategories([]);
      }
    }

    loadCategories();
    return () => {
      isActive = false;
    };
  }, []);

  useEffect(() => {
    if (categoryHintFromQuery === "" || categories.length === 0) {
      return;
    }
    if (state.categoryId !== "") {
      return;
    }

    const matched = categories.find((category) =>
      category.slug.includes(categoryHintFromQuery)
    );
    if (!matched) {
      return;
    }
    setState((previous) => ({
      ...previous,
      categoryId: String(matched.id),
    }));
  }, [categories, categoryHintFromQuery, state.categoryId]);

  useEffect(() => {
    if (currentStep !== 5) {
      return;
    }
    if (state.title.trim() !== "" || state.serviceNeed.trim() === "") {
      return;
    }
    setState((previous) => ({
      ...previous,
      title: sentenceCase(previous.serviceNeed).slice(0, 160),
    }));
  }, [currentStep, state.serviceNeed, state.title]);

  useEffect(() => {
    if (state.serviceNeed.trim() === lastPlannedNeed) {
      return;
    }
    setPlannerResult(null);
    setPlannerError(null);
  }, [lastPlannedNeed, state.serviceNeed]);

  const aiSuggestedCategory = useMemo(() => {
    if (!plannerResult?.category_id) {
      return null;
    }
    return (
      categories.find((category) => category.id === plannerResult.category_id) ?? null
    );
  }, [categories, plannerResult?.category_id]);

  const suggestedCategory = useMemo(() => {
    return aiSuggestedCategory ?? suggestCategory(categories, state.serviceNeed);
  }, [aiSuggestedCategory, categories, state.serviceNeed]);
  const selectedCategory = useMemo(
    () => categories.find((category) => String(category.id) === state.categoryId) ?? null,
    [categories, state.categoryId]
  );

  useEffect(() => {
    let isActive = true;

    async function loadAvailabilitySignals() {
      const suburb = state.suburb.trim();
      const postcode = state.postcode.trim();
      if (
        !availabilityHeatmapEnabled ||
        currentStep !== 7 ||
        (suburb === "" && postcode === "")
      ) {
        setCategoryAvailability([]);
        setAvailabilitySnapshot(null);
        setIsLoadingAvailability(false);
        setAvailabilityError(null);
        return;
      }

      setIsLoadingAvailability(true);
      setAvailabilityError(null);
      try {
        const categoriesResponse = await getCategoryAvailability({
          suburb: suburb || undefined,
          postcode: postcode || undefined,
          limit: 5,
        });
        if (!isActive) {
          return;
        }

        if (!categoriesResponse.data.enabled) {
          setCategoryAvailability([]);
          setAvailabilitySnapshot(null);
          return;
        }

        setCategoryAvailability(categoriesResponse.data.items);

        if (!selectedCategory) {
          setAvailabilitySnapshot(null);
          return;
        }

        try {
          const snapshotResponse = await getAvailabilitySnapshot({
            category: selectedCategory.slug,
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
          setAvailabilityError("Availability signals are temporarily unavailable.");
        }
        setCategoryAvailability([]);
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
    availabilityHeatmapEnabled,
    currentStep,
    selectedCategory,
    state.postcode,
    state.suburb,
  ]);

  const canProceed = canProceedStep(currentStep, state);

  const analyzeServiceNeed = async () => {
    if (!aiJobPlannerEnabled) {
      setPlannerResult(null);
      setPlannerError(
        "AI suggestions are turned off by admin. Continue with manual category selection."
      );
      return;
    }

    const description = state.serviceNeed.trim();
    if (description.length < 8) {
      return;
    }
    if (description === lastPlannedNeed) {
      return;
    }

    setIsPlanning(true);
    setPlannerError(null);

    try {
      const response = await planJob({ description });
      const planned = response.data;
      setPlannerResult(planned);
      setLastPlannedNeed(description);

      if (planned.category_id) {
        setState((previous) => {
          if (previous.categoryId !== "") {
            return previous;
          }
          return {
            ...previous,
            categoryId: String(planned.category_id),
          };
        });
      }
    } catch {
      setPlannerResult(null);
      setPlannerError(
        "AI suggestions are temporarily unavailable. You can continue with manual category selection."
      );
      setLastPlannedNeed(description);
    } finally {
      setIsPlanning(false);
    }
  };

  const onNext = async () => {
    if (!canProceed || currentStep >= steps.length) {
      return;
    }

    if (currentStep === 1) {
      await analyzeServiceNeed();
    }

    setCurrentStep((previous) => Math.min(steps.length, previous + 1));
  };

  const onBack = () => {
    setCurrentStep((previous) => Math.max(1, previous - 1));
  };

  const onSubmit = async () => {
    if (currentStep !== steps.length || !canProceed) {
      return;
    }

    setSubmitError(null);
    setIsSubmitting(true);

    try {
      const session = await ensureCustomerSession({
        email: state.email.trim(),
        password: state.password,
        register,
        login,
      });

      const token = session.token;

      const profilePayload = {
        first_name: state.firstName.trim(),
        last_name: state.lastName.trim(),
        phone: state.phone.trim(),
        suburb: state.suburb.trim(),
        postcode: state.postcode.trim(),
      };

      try {
        await createCustomerProfile(profilePayload, token);
      } catch (error) {
        if (error instanceof APIClientError && error.status === 409) {
          await updateCustomerProfile(profilePayload, token);
        } else {
          throw error;
        }
      }

      const response = await createJob(
        {
          title: state.title.trim(),
          description: state.description.trim(),
          category_id: Number(state.categoryId),
          urgency: state.urgency as JobUrgency,
          preferred_time: state.preferredTime.trim(),
          suburb: state.suburb.trim(),
          postcode: state.postcode.trim(),
          property_type: state.propertyType as JobPropertyType,
          budget_min: toOptionalNumber(state.budgetMin),
          budget_max: toOptionalNumber(state.budgetMax),
        },
        token
      );

      setCreatedJob(response.data);
    } catch (error) {
      if (error instanceof APIClientError) {
        setSubmitError(error.message);
      } else {
        setSubmitError("We could not submit your job. Please try again.");
      }
    } finally {
      setIsSubmitting(false);
    }
  };

  const uploadAndDiagnosePhoto = async (file: File) => {
    setIsAnalyzingPhoto(true);
    setPhotoDiagnosisError(null);

    try {
      const response = await diagnoseJobImage({ image: file, jobID: draftJobID });
      const diagnosis = response.data;
      setPhotoDiagnosis(diagnosis);

      if (
        state.categoryId === "" &&
        diagnosis.recommended_category_ids &&
        diagnosis.recommended_category_ids.length > 0
      ) {
        setState((previous) => ({
          ...previous,
          categoryId: String(diagnosis.recommended_category_ids?.[0] ?? ""),
        }));
      }
    } catch (error) {
      if (error instanceof APIClientError) {
        setPhotoDiagnosisError(error.message);
      } else {
        setPhotoDiagnosisError("Image analysis unavailable. Please describe the problem.");
      }
    } finally {
      setIsAnalyzingPhoto(false);
    }
  };

  if (createdJob) {
    return (
      <section className="mx-auto w-full max-w-3xl px-4 py-10 sm:px-6 lg:px-8">
        <SuccessStateCard
          title="Your job request is now live"
          message="Tradies will start receiving your request based on category and service area matching."
          points={[
            "Your customer account has been created and signed in.",
            `Job reference: ${createdJob.id}`,
            "You can now compare incoming quotes from your dashboard.",
          ]}
          actions={[
            {
              label: "View my job",
              href: `/customer/jobs/${createdJob.id}`,
              variant: "cta",
            },
            { label: "Open dashboard", href: "/customer/dashboard" },
            { label: "Post another job", href: "/start-job", variant: "outline" },
          ]}
        />
      </section>
    );
  }

  if (!guestJobPostingEnabled) {
    return (
      <section className="mx-auto w-full max-w-3xl space-y-4 px-4 py-10 sm:px-6 lg:px-8">
        <Card>
          <CardContent className="space-y-3 pt-6">
            <h1 className="text-2xl font-semibold tracking-tight">Guest job posting is disabled</h1>
            <p className="text-sm text-muted-foreground">
              This flow is currently disabled by admin. Sign in to post a job from your customer
              dashboard.
            </p>
            <div className="flex flex-wrap gap-3">
              <Link href="/auth/login?next=/customer/jobs/new">
                <Button variant="cta">Login to post a job</Button>
              </Link>
              <Link href="/auth/register">
                <Button variant="outline">Create account</Button>
              </Link>
            </div>
          </CardContent>
        </Card>
      </section>
    );
  }

  return (
    <section className="mx-auto w-full max-w-3xl space-y-6 px-4 py-10 sm:px-6 lg:px-8">
      <header className="space-y-2">
        <p className="text-xs font-semibold uppercase tracking-[0.14em] text-primary">
          Guest-first customer flow
        </p>
        <h1 className="text-3xl font-semibold tracking-tight sm:text-4xl">
          Post your job with guided steps
        </h1>
        <p className="text-sm text-muted-foreground sm:text-base">
          No account wall at the start. We collect contact details near the end so the process is
          easy and low-friction.
        </p>
      </header>

      <MultiStepWizard
        title="Customer Job Wizard"
        subtitle={`Step ${currentStep} of ${steps.length}: ${steps[currentStep - 1]}`}
        steps={steps}
        currentStep={currentStep}
        onNext={onNext}
        onBack={onBack}
        onSubmit={onSubmit}
        nextLabel={
          currentStep === steps.length
            ? "Submit job request"
            : isPlanning
              ? "Analyzing..."
              : "Continue"
        }
        canProceed={canProceed}
        isSubmitting={isSubmitting || isPlanning}
      >
        {renderStep({
          currentStep,
          state,
          categories,
          suggestedCategory,
          plannerResult,
          plannerError,
          isPlanning,
          photoDiagnosisEnabled,
          photoDiagnosis,
          photoDiagnosisError,
          isAnalyzingPhoto,
          availabilityHeatmapEnabled,
          categoryAvailability,
          availabilitySnapshot,
          isLoadingAvailability,
          availabilityError,
          onUploadPhoto: uploadAndDiagnosePhoto,
          updateState: setState,
        })}
        <InlineFormError message={submitError} />
      </MultiStepWizard>
    </section>
  );
}

function renderStep({
  currentStep,
  state,
  categories,
  suggestedCategory,
  plannerResult,
  plannerError,
  isPlanning,
  photoDiagnosisEnabled,
  photoDiagnosis,
  photoDiagnosisError,
  isAnalyzingPhoto,
  availabilityHeatmapEnabled,
  categoryAvailability,
  availabilitySnapshot,
  isLoadingAvailability,
  availabilityError,
  onUploadPhoto,
  updateState,
}: {
  currentStep: number;
  state: WizardState;
  categories: Category[];
  suggestedCategory: Category | null;
  plannerResult: JobPlanResponse | null;
  plannerError: string | null;
  isPlanning: boolean;
  photoDiagnosisEnabled: boolean;
  photoDiagnosis: ImageDiagnosisResponse | null;
  photoDiagnosisError: string | null;
  isAnalyzingPhoto: boolean;
  availabilityHeatmapEnabled: boolean;
  categoryAvailability: CategoryAvailabilityItem[];
  availabilitySnapshot: AvailabilitySnapshotResponse | null;
  isLoadingAvailability: boolean;
  availabilityError: string | null;
  onUploadPhoto: (file: File) => Promise<void>;
  updateState: Dispatch<SetStateAction<WizardState>>;
}) {
  if (currentStep === 1) {
    return (
      <div className="space-y-4">
        <FormField
          label="What do you need help with?"
          htmlFor="service-need"
          hint="Describe the problem in plain words. We will suggest a category for you."
        >
          <JobTypeAutocompleteInput
            id="service-need"
            value={state.serviceNeed}
            categories={categories}
            onChange={(value) =>
              updateState((previous) => ({
                ...previous,
                serviceNeed: value,
              }))
            }
            onSelect={(selection) => {
              if (!selection.categorySlugHint) {
                return;
              }

              const matchedCategory = categories.find((category) =>
                category.slug.includes(selection.categorySlugHint ?? "")
              );
              if (!matchedCategory) {
                return;
              }

              updateState((previous) => ({
                ...previous,
                categoryId: String(matchedCategory.id),
              }));
            }}
          />
        </FormField>
        <p className="rounded-lg border border-primary/20 bg-primary/5 px-3 py-2 text-xs text-muted-foreground">
          AI planning is advisory only. You can always choose a different category in the next
          step.
        </p>
      </div>
    );
  }

  if (currentStep === 2) {
    return (
      <div className="space-y-4">
        {isPlanning ? (
          <Card className="border-border bg-card">
            <CardContent className="p-4">
              <p className="text-sm font-semibold text-foreground">
                Analyzing your description...
              </p>
              <p className="text-sm text-muted-foreground">
                We are preparing category, urgency, and question suggestions.
              </p>
            </CardContent>
          </Card>
        ) : null}

        {plannerResult ? (
          <Card className="border-primary/30 bg-primary/5">
            <CardContent className="space-y-3 p-4">
              <div className="flex flex-wrap items-center justify-between gap-3">
                <div>
                  <p className="text-sm font-semibold text-foreground">
                    AI suggested category
                  </p>
                  <p className="text-sm text-muted-foreground">{plannerResult.category}</p>
                </div>
                {plannerResult.category_id ? (
                  <Button
                    type="button"
                    onClick={() =>
                      updateState((previous) => ({
                        ...previous,
                        categoryId: String(plannerResult.category_id),
                      }))
                    }
                  >
                    Use suggestion
                  </Button>
                ) : null}
              </div>
              <div className="grid gap-2 sm:grid-cols-2">
                <SummaryRow label="Urgency estimate" value={plannerResult.urgency} />
                <SummaryRow
                  label="Estimated duration"
                  value={plannerResult.estimated_duration}
                />
              </div>
              {plannerResult.suggested_questions.length > 0 ? (
                <div className="space-y-2">
                  <p className="text-xs font-semibold uppercase tracking-[0.12em] text-primary">
                    Suggested questions
                  </p>
                  <ul className="space-y-1 text-sm text-muted-foreground">
                    {plannerResult.suggested_questions.slice(0, 3).map((question) => (
                      <li key={question}>• {question}</li>
                    ))}
                  </ul>
                </div>
              ) : null}
            </CardContent>
          </Card>
        ) : null}

        {plannerError ? (
          <Card className="border-amber-300/40 bg-amber-50 dark:border-amber-500/30 dark:bg-amber-500/10">
            <CardContent className="p-4">
              <p className="text-sm text-foreground">{plannerError}</p>
            </CardContent>
          </Card>
        ) : null}

        {suggestedCategory ? (
          <Card className="border-primary/30 bg-primary/5">
            <CardContent className="flex flex-wrap items-center justify-between gap-3 p-4">
              <div>
                <p className="text-sm font-semibold text-foreground">Suggested category</p>
                <p className="text-sm text-muted-foreground">{suggestedCategory.name}</p>
              </div>
              <Button
                type="button"
                onClick={() =>
                  updateState((previous) => ({
                    ...previous,
                    categoryId: String(suggestedCategory.id),
                  }))
                }
              >
                Use suggestion
              </Button>
            </CardContent>
          </Card>
        ) : null}

        <FormField label="Choose the closest category" htmlFor="category">
          <select
            id="category"
            value={state.categoryId}
            onChange={(event) =>
              updateState((previous) => ({
                ...previous,
                categoryId: event.target.value,
              }))
            }
            className="flex h-11 w-full rounded-xl border border-input bg-background px-3 text-sm shadow-sm outline-none focus-visible:border-primary focus-visible:ring-2 focus-visible:ring-primary/20"
          >
            <option value="">Select category</option>
            {categories.map((category) => (
              <option key={category.id} value={category.id}>
                {category.name}
              </option>
            ))}
          </select>
        </FormField>
      </div>
    );
  }

  if (currentStep === 3) {
    return (
      <div className="grid gap-3 sm:grid-cols-3">
        {urgencyOptions.map((option) => {
          const isActive = state.urgency === option.value;
          return (
            <button
              key={option.value}
              type="button"
              onClick={() =>
                updateState((previous) => ({
                  ...previous,
                  urgency: option.value,
                }))
              }
              className={`rounded-xl border p-4 text-left transition ${
                isActive
                  ? "border-primary bg-primary/10"
                  : "border-border bg-background hover:border-primary/30"
              }`}
            >
              <p className="text-sm font-semibold text-foreground">{option.label}</p>
              <p className="mt-1 text-xs text-muted-foreground">{option.help}</p>
            </button>
          );
        })}
      </div>
    );
  }

  if (currentStep === 4) {
    return (
      <div className="grid gap-3 sm:grid-cols-2">
        {propertyOptions.map((option) => {
          const isActive = state.propertyType === option.value;
          return (
            <button
              key={option.value}
              type="button"
              onClick={() =>
                updateState((previous) => ({
                  ...previous,
                  propertyType: option.value,
                }))
              }
              className={`rounded-xl border p-4 text-left text-sm font-semibold transition ${
                isActive
                  ? "border-primary bg-primary/10"
                  : "border-border bg-background hover:border-primary/30"
              }`}
            >
              {option.label}
            </button>
          );
        })}
      </div>
    );
  }

  if (currentStep === 5) {
    return (
      <div className="space-y-4">
        <FormField label="Job title" htmlFor="job-title">
          <Input
            id="job-title"
            value={state.title}
            onChange={(event) =>
              updateState((previous) => ({ ...previous, title: event.target.value }))
            }
            placeholder="Short summary of the job"
            maxLength={160}
          />
        </FormField>

        <FormField label="Job details" htmlFor="job-description">
          <textarea
            id="job-description"
            value={state.description}
            onChange={(event) =>
              updateState((previous) => ({ ...previous, description: event.target.value }))
            }
            className="min-h-36 w-full rounded-xl border border-input bg-background px-3 py-2 text-sm shadow-sm outline-none focus-visible:border-primary focus-visible:ring-2 focus-visible:ring-primary/20"
            placeholder="Include what is broken, site access notes, and any relevant details."
          />
        </FormField>

        <FormField
          label="Preferred time (optional)"
          htmlFor="preferred-time"
          hint="Example: weekdays after 5pm, weekends, or ASAP morning."
        >
          <Input
            id="preferred-time"
            value={state.preferredTime}
            onChange={(event) =>
              updateState((previous) => ({ ...previous, preferredTime: event.target.value }))
            }
            placeholder="Best time for the tradie to visit"
          />
        </FormField>

        <div className="grid gap-3 sm:grid-cols-2">
          <FormField label="Budget min (optional)" htmlFor="budget-min">
            <Input
              id="budget-min"
              inputMode="decimal"
              value={state.budgetMin}
              onChange={(event) =>
                updateState((previous) => ({ ...previous, budgetMin: event.target.value }))
              }
              placeholder="200"
            />
          </FormField>
          <FormField label="Budget max (optional)" htmlFor="budget-max">
            <Input
              id="budget-max"
              inputMode="decimal"
              value={state.budgetMax}
              onChange={(event) =>
                updateState((previous) => ({ ...previous, budgetMax: event.target.value }))
              }
              placeholder="500"
            />
          </FormField>
        </div>
      </div>
    );
  }

  if (currentStep === 6) {
    return (
      <div className="space-y-4">
        <Card className="border-border/80 bg-card/95">
          <CardContent className="space-y-3 p-4">
            <p className="text-sm font-semibold text-foreground">Upload a job photo (optional)</p>
            <p className="text-sm text-muted-foreground">
              Uploading a photo can help suggest issue hints and relevant tradie categories.
              Suggestions are advisory only.
            </p>
            <JobImageUploader isUploading={isAnalyzingPhoto} onUpload={onUploadPhoto} />

            {!photoDiagnosisEnabled ? (
              <p className="rounded-lg border border-amber-300/50 bg-amber-50 px-3 py-2 text-xs text-amber-800 dark:border-amber-500/30 dark:bg-amber-500/10 dark:text-amber-200">
                AI diagnosis is currently disabled by admin. Upload still works and you can
                continue with manual category selection.
              </p>
            ) : null}

            {isAnalyzingPhoto ? <AnalysisLoadingState /> : null}

            {photoDiagnosis ? (
              <DiagnosisResultCard
                result={photoDiagnosis}
                onUseSuggestedCategory={(categoryID) =>
                  updateState((previous) => ({
                    ...previous,
                    categoryId: String(categoryID),
                  }))
                }
              />
            ) : null}
            <InlineFormError message={photoDiagnosisError} />

            <FormField label="Photo notes (optional)" htmlFor="photo-note">
              <textarea
                id="photo-note"
                value={state.photoNote}
                onChange={(event) =>
                  updateState((previous) => ({ ...previous, photoNote: event.target.value }))
                }
                className="min-h-24 w-full rounded-xl border border-input bg-background px-3 py-2 text-sm shadow-sm outline-none focus-visible:border-primary focus-visible:ring-2 focus-visible:ring-primary/20"
                placeholder="Example: Photo shows cracked tile near shower drain."
              />
            </FormField>
          </CardContent>
        </Card>
      </div>
    );
  }

  if (currentStep === 7) {
    return (
      <div className="space-y-4">
        <FormField
          label="Suburb or postcode"
          htmlFor="job-location"
          hint="Start typing to see Australian location suggestions."
        >
          <LocationAutocompleteInput
            id="job-location"
            value={state.locationQuery}
            onChange={(value) =>
              updateState((previous) => ({
                ...previous,
                locationQuery: value,
              }))
            }
            onSelect={(location) =>
              updateState((previous) => ({
                ...previous,
                locationQuery: location.label,
                suburb: location.suburb,
                postcode: location.postcode,
                stateCode: location.state,
              }))
            }
          />
        </FormField>

        <div className="grid gap-3 sm:grid-cols-3">
          <FormField label="Suburb" htmlFor="suburb">
            <Input
              id="suburb"
              value={state.suburb}
              onChange={(event) =>
                updateState((previous) => ({ ...previous, suburb: event.target.value }))
              }
              placeholder="Parramatta"
            />
          </FormField>
          <FormField label="State" htmlFor="state">
            <Input
              id="state"
              value={state.stateCode}
              onChange={(event) =>
                updateState((previous) => ({ ...previous, stateCode: event.target.value }))
              }
              placeholder="NSW"
            />
          </FormField>
          <FormField label="Postcode" htmlFor="postcode">
            <Input
              id="postcode"
              value={state.postcode}
              onChange={(event) =>
                updateState((previous) => ({ ...previous, postcode: event.target.value }))
              }
              placeholder="2150"
            />
          </FormField>
        </div>

        {availabilityHeatmapEnabled ? (
          <Card className="border-border/80 bg-card/95">
            <CardContent className="space-y-4 p-4">
              <div>
                <p className="text-sm font-semibold text-foreground">
                  Tradie availability in this area
                </p>
                <p className="text-xs text-muted-foreground">
                  These indicators are advisory signals to help set quote-response expectations.
                </p>
              </div>

              {availabilityError ? <InlineFormError message={availabilityError} /> : null}
              {isLoadingAvailability ? (
                <div className="flex items-center gap-2 rounded-lg border border-border/70 bg-muted/30 px-3 py-2 text-xs text-muted-foreground">
                  <span className="inline-block size-3 animate-spin rounded-full border-2 border-primary border-t-transparent" />
                  Checking local tradie availability...
                </div>
              ) : null}

              {!isLoadingAvailability && availabilitySnapshot?.enabled ? (
                <AvailabilityIndicator
                  title={`${availabilitySnapshot.category ?? "Selected category"} availability`}
                  subtitle={availabilitySnapshot.location}
                  level={availabilitySnapshot.availability_level ?? "medium"}
                  score={availabilitySnapshot.availability_score ?? 0}
                  activeTradies={availabilitySnapshot.active_tradies ?? 0}
                  recentJobs={availabilitySnapshot.recent_jobs ?? 0}
                  recentQuotes={availabilitySnapshot.recent_quotes ?? 0}
                  avgResponseMinutes={availabilitySnapshot.avg_response_minutes}
                  compact
                />
              ) : null}

              {!isLoadingAvailability && categoryAvailability.length > 0 ? (
                <CategoryAvailabilityMap
                  title="Category availability nearby"
                  description="Higher availability usually means faster quote responses."
                  items={categoryAvailability}
                  locationLabel={buildLocationSummary(state.suburb, state.postcode)}
                />
              ) : null}
            </CardContent>
          </Card>
        ) : null}
      </div>
    );
  }

  if (currentStep === 8) {
    return (
      <div className="space-y-4">
        <p className="text-sm text-muted-foreground">
          Final details. We create your account now so you can review quotes and job updates.
        </p>
        <div className="grid gap-3 sm:grid-cols-2">
          <FormField label="First name" htmlFor="first-name">
            <Input
              id="first-name"
              value={state.firstName}
              onChange={(event) =>
                updateState((previous) => ({ ...previous, firstName: event.target.value }))
              }
            />
          </FormField>
          <FormField label="Last name" htmlFor="last-name">
            <Input
              id="last-name"
              value={state.lastName}
              onChange={(event) =>
                updateState((previous) => ({ ...previous, lastName: event.target.value }))
              }
            />
          </FormField>
          <FormField label="Phone" htmlFor="phone" hint="You can later log in via email flow in MVP.">
            <Input
              id="phone"
              value={state.phone}
              onChange={(event) =>
                updateState((previous) => ({ ...previous, phone: event.target.value }))
              }
              placeholder="04xx xxx xxx"
            />
          </FormField>
          <FormField label="Email" htmlFor="email">
            <Input
              id="email"
              type="email"
              value={state.email}
              onChange={(event) =>
                updateState((previous) => ({ ...previous, email: event.target.value }))
              }
              placeholder="you@example.com"
            />
          </FormField>
          <FormField label="Password" htmlFor="password">
            <Input
              id="password"
              type="password"
              value={state.password}
              onChange={(event) =>
                updateState((previous) => ({ ...previous, password: event.target.value }))
              }
              placeholder="At least 8 characters"
            />
          </FormField>
          <FormField label="Confirm password" htmlFor="confirm-password">
            <Input
              id="confirm-password"
              type="password"
              value={state.confirmPassword}
              onChange={(event) =>
                updateState((previous) => ({ ...previous, confirmPassword: event.target.value }))
              }
            />
          </FormField>
        </div>
      </div>
    );
  }

  return (
    <Card className="border-border/70">
      <CardContent className="space-y-4 p-5 text-sm">
        <p className="font-semibold text-foreground">Review your job request</p>
        <SummaryRow label="Service need" value={state.serviceNeed} />
        <SummaryRow
          label="Category"
          value={
            categories.find((category) => String(category.id) === state.categoryId)?.name || "-"
          }
        />
        <SummaryRow label="Urgency" value={state.urgency || "-"} />
        <SummaryRow label="Property type" value={state.propertyType || "-"} />
        <SummaryRow
          label="Location"
          value={`${state.suburb}, ${state.stateCode} ${state.postcode}`.trim()}
        />
        <SummaryRow
          label="Photo diagnosis"
          value={
            photoDiagnosis
              ? `${photoDiagnosis.analysis_status} (${photoDiagnosis.possible_issues.length} issue hints)`
              : "Not provided"
          }
        />
        <SummaryRow label="Contact email" value={state.email} />
        <p className="rounded-lg border border-primary/20 bg-primary/5 p-3 text-xs text-muted-foreground">
          After submit: your account is created, your job is posted, and matched tradies can start
          responding with quotes.
        </p>
      </CardContent>
    </Card>
  );
}

function SummaryRow({ label, value }: { label: string; value: string }) {
  return (
    <div className="flex items-start justify-between gap-3 border-b border-border/70 pb-2 last:border-b-0 last:pb-0">
      <span className="font-medium text-muted-foreground">{label}</span>
      <span className="max-w-[70%] text-right text-foreground">{value || "-"}</span>
    </div>
  );
}

function buildLocationSummary(suburb: string, postcode: string) {
  const normalizedSuburb = suburb.trim();
  const normalizedPostcode = postcode.trim();
  if (normalizedSuburb && normalizedPostcode) {
    return `${normalizedSuburb} ${normalizedPostcode}`;
  }
  return normalizedSuburb || normalizedPostcode || "Selected area";
}

function canProceedStep(step: number, state: WizardState) {
  switch (step) {
    case 1:
      return state.serviceNeed.trim().length >= 3;
    case 2:
      return state.categoryId !== "";
    case 3:
      return state.urgency !== "";
    case 4:
      return state.propertyType !== "";
    case 5: {
      if (state.title.trim() === "" || state.description.trim() === "") {
        return false;
      }
      const budgetMin = toOptionalNumber(state.budgetMin);
      const budgetMax = toOptionalNumber(state.budgetMax);
      if (budgetMin !== undefined && budgetMin < 0) {
        return false;
      }
      if (budgetMax !== undefined && budgetMax < 0) {
        return false;
      }
      if (budgetMin !== undefined && budgetMax !== undefined && budgetMax < budgetMin) {
        return false;
      }
      return true;
    }
    case 6:
      return true;
    case 7:
      return state.suburb.trim().length > 0 && state.postcode.trim().length > 0;
    case 8:
      return (
        state.firstName.trim().length > 0 &&
        state.lastName.trim().length > 0 &&
        state.email.trim().length > 0 &&
        isEmail(state.email.trim()) &&
        state.password.length >= 8 &&
        state.password === state.confirmPassword
      );
    case 9:
      return true;
    default:
      return false;
  }
}

function suggestCategory(categories: Category[], serviceNeed: string): Category | null {
  if (categories.length === 0) {
    return null;
  }

  const query = serviceNeed.toLowerCase();
  const matchByKeyword = (keywords: string[], fallbackName: string): Category | null => {
    if (!keywords.some((keyword) => query.includes(keyword))) {
      return null;
    }

    return (
      categories.find((category) => category.slug.includes(fallbackName)) ||
      categories.find((category) => category.name.toLowerCase().includes(fallbackName)) ||
      null
    );
  };

  return (
    matchByKeyword(["leak", "pipe", "plumb", "drain", "tap", "hot water"], "plumb") ||
    matchByKeyword(["power", "switch", "elect", "light", "air con"], "elect") ||
    matchByKeyword(["paint", "wall", "ceiling"], "paint") ||
    matchByKeyword(["garden", "lawn", "yard", "landscape", "arbor"], "garden") ||
    matchByKeyword(["clean", "vacuum", "mop", "carpet"], "clean") ||
    matchByKeyword(["roof", "tile", "gutter", "skylight"], "roof") ||
    matchByKeyword(["pest", "termite", "cockroach"], "pest") ||
    matchByKeyword(["fix", "repair", "handyman", "waterproof"], "handy") ||
    matchByKeyword(["appliance", "fridge", "washer"], "appliance") ||
    matchByKeyword(["wood", "cabinet", "carp", "fence", "deck"], "carp") ||
    null
  );
}

async function ensureCustomerSession({
  email,
  password,
  register,
  login,
}: {
  email: string;
  password: string;
  register: (input: {
    email: string;
    password: string;
    role: "customer" | "tradie";
  }) => Promise<{ token: string }>;
  login: (input: { email: string; password: string }) => Promise<{ token: string }>;
}) {
  try {
    return await register({
      email,
      password,
      role: "customer",
    });
  } catch (error) {
    if (
      error instanceof APIClientError &&
      (error.status === 409 || error.message.toLowerCase().includes("already"))
    ) {
      return login({ email, password });
    }
    throw error;
  }
}

function toOptionalNumber(value: string) {
  const trimmed = value.trim();
  if (trimmed === "") {
    return undefined;
  }

  const parsed = Number(trimmed);
  if (!Number.isFinite(parsed)) {
    return undefined;
  }
  return parsed;
}

function isEmail(value: string) {
  return /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(value);
}

function sentenceCase(value: string) {
  const trimmed = value.trim();
  if (trimmed.length === 0) {
    return "";
  }
  return `${trimmed.charAt(0).toUpperCase()}${trimmed.slice(1)}`;
}

function createDraftJobID() {
  if (typeof crypto !== "undefined" && typeof crypto.randomUUID === "function") {
    return `draft-${crypto.randomUUID()}`;
  }
  return `draft-${Math.random().toString(36).slice(2, 10)}`;
}
