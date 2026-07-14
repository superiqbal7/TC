"use client";

import { useEffect, useState, type Dispatch, type SetStateAction } from "react";
import Link from "next/link";

import { FormField } from "@/components/forms/form-field";
import { LocationAutocompleteInput } from "@/components/forms/location-autocomplete-input";
import { InlineFormError } from "@/components/feedback/error-message";
import { MultiStepWizard } from "@/components/onboarding/multi-step-wizard";
import { SuccessStateCard } from "@/components/onboarding/success-state-card";
import { Button } from "@/components/ui/button";
import { Card, CardContent } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { useAuth } from "@/hooks/use-auth";
import { getCategories, type Category } from "@/lib/api/categories";
import { APIClientError } from "@/lib/api/client";
import { useFeatureFlag } from "@/lib/feature-flags";
import {
  createTradieProfile,
  updateTradieProfile,
  type TradieProfile,
} from "@/lib/api/tradies";
import type { LocationSuggestion } from "@/lib/location";

const steps = ["Location", "Trade", "Business", "Service Area", "Contact", "Confirm"];

interface TradieWizardState {
  businessLocationQuery: string;
  businessSuburb: string;
  businessState: string;
  businessPostcode: string;
  categoryId: string;
  businessName: string;
  description: string;
  phone: string;
  website: string;
  serviceLocationQuery: string;
  city: string;
  serviceState: string;
  servicePostcode: string;
  contactName: string;
  email: string;
  password: string;
  confirmPassword: string;
}

const initialState: TradieWizardState = {
  businessLocationQuery: "",
  businessSuburb: "",
  businessState: "",
  businessPostcode: "",
  categoryId: "",
  businessName: "",
  description: "",
  phone: "",
  website: "",
  serviceLocationQuery: "",
  city: "",
  serviceState: "",
  servicePostcode: "",
  contactName: "",
  email: "",
  password: "",
  confirmPassword: "",
};

export default function JoinTradiePage() {
  const { register, login } = useAuth();
  const guestTradieOnboardingEnabled = useFeatureFlag("guest_tradie_onboarding", true);

  const [currentStep, setCurrentStep] = useState(1);
  const [categories, setCategories] = useState<Category[]>([]);
  const [state, setState] = useState<TradieWizardState>(initialState);
  const [submitError, setSubmitError] = useState<string | null>(null);
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [profile, setProfile] = useState<TradieProfile | null>(null);

  useEffect(() => {
    let isActive = true;

    async function loadCategories() {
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
      }
    }

    loadCategories();
    return () => {
      isActive = false;
    };
  }, []);

  useEffect(() => {
    if (state.servicePostcode !== "" || state.businessPostcode === "") {
      return;
    }
    setState((previous) => ({
      ...previous,
      serviceLocationQuery:
        previous.businessSuburb !== ""
          ? `${previous.businessSuburb}, ${previous.businessState} ${previous.businessPostcode}`
          : previous.serviceLocationQuery,
      city: previous.businessSuburb || previous.city,
      serviceState: previous.businessState || previous.serviceState,
      servicePostcode: previous.businessPostcode,
    }));
  }, [
    state.businessPostcode,
    state.businessState,
    state.businessSuburb,
    state.servicePostcode,
  ]);

  const canProceed = canProceedStep(currentStep, state);

  const onNext = () => {
    if (!canProceed || currentStep >= steps.length) {
      return;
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

    setIsSubmitting(true);
    setSubmitError(null);

    try {
      const session = await ensureTradieSession({
        email: state.email.trim(),
        password: state.password,
        register,
        login,
      });
      const token = session.token;

      const profilePayload = {
        business_name: state.businessName.trim(),
        description: state.description.trim(),
        phone: state.phone.trim(),
        website: state.website.trim(),
        category_ids: [Number(state.categoryId)],
        service_areas: [
          {
            city: state.city.trim(),
            postcode: state.servicePostcode.trim(),
          },
        ],
      };

      try {
        const created = await createTradieProfile(profilePayload, token);
        setProfile(created.data);
      } catch (error) {
        if (error instanceof APIClientError && error.status === 409) {
          const updated = await updateTradieProfile(profilePayload, token);
          setProfile(updated.data);
        } else {
          throw error;
        }
      }
    } catch (error) {
      if (error instanceof APIClientError) {
        setSubmitError(error.message);
      } else {
        setSubmitError("We could not complete tradie onboarding. Please try again.");
      }
    } finally {
      setIsSubmitting(false);
    }
  };

  if (profile) {
    return (
      <section className="mx-auto w-full max-w-3xl px-4 py-10 sm:px-6 lg:px-8">
        <SuccessStateCard
          title="Your tradie account is ready"
          message="Your onboarding details were saved successfully. You can now receive matched leads and start sending quotes."
          points={[
            `Business profile: ${profile.business_name}`,
            `Main service area: ${
              profile.service_areas[0]
                ? `${profile.service_areas[0].city} ${profile.service_areas[0].postcode}`
                : "Configured"
            }`,
            "Open your tradie dashboard to review leads and profile status.",
          ]}
          actions={[
            { label: "Open tradie dashboard", href: "/tradie/dashboard", variant: "cta" },
            { label: "Edit profile", href: "/tradie/profile" },
            { label: "Browse public listing", href: "/tradies", variant: "outline" },
          ]}
        />
      </section>
    );
  }

  if (!guestTradieOnboardingEnabled) {
    return (
      <section className="mx-auto w-full max-w-3xl space-y-4 px-4 py-10 sm:px-6 lg:px-8">
        <Card>
          <CardContent className="space-y-3 pt-6">
            <h1 className="text-2xl font-semibold tracking-tight">
              Guest tradie onboarding is disabled
            </h1>
            <p className="text-sm text-muted-foreground">
              This guided guest flow is currently disabled by admin. Sign in or register to manage
              your tradie profile directly.
            </p>
            <div className="flex flex-wrap gap-3">
              <Link href="/auth/login?next=/tradie/profile">
                <Button variant="cta">Login as tradie</Button>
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
          Guest-first tradie onboarding
        </p>
        <h1 className="text-3xl font-semibold tracking-tight sm:text-4xl">
          Join TradieConnect in minutes
        </h1>
        <p className="text-sm text-muted-foreground sm:text-base">
          This guided flow is built for busy tradies. We keep the steps clear so you can start
          receiving relevant local leads quickly.
        </p>
      </header>

      <MultiStepWizard
        title="Tradie Onboarding Wizard"
        subtitle={`Step ${currentStep} of ${steps.length}: ${steps[currentStep - 1]}`}
        steps={steps}
        currentStep={currentStep}
        onNext={onNext}
        onBack={onBack}
        onSubmit={onSubmit}
        nextLabel={currentStep === steps.length ? "Create tradie account" : "Continue"}
        canProceed={canProceed}
        isSubmitting={isSubmitting}
      >
        {renderStep({ currentStep, state, categories, updateState: setState })}
        <InlineFormError message={submitError} />
      </MultiStepWizard>
    </section>
  );
}

function renderStep({
  currentStep,
  state,
  categories,
  updateState,
}: {
  currentStep: number;
  state: TradieWizardState;
  categories: Category[];
  updateState: Dispatch<SetStateAction<TradieWizardState>>;
}) {
  if (currentStep === 1) {
    return (
      <div className="space-y-4">
        <FormField
          label="Business suburb or postcode"
          htmlFor="business-location"
          hint="Use Australian location suggestions to set your base area."
        >
          <LocationAutocompleteInput
            id="business-location"
            value={state.businessLocationQuery}
            onChange={(value) =>
              updateState((previous) => ({ ...previous, businessLocationQuery: value }))
            }
            onSelect={(location: LocationSuggestion) =>
              updateState((previous) => ({
                ...previous,
                businessLocationQuery: location.label,
                businessSuburb: location.suburb,
                businessState: location.state,
                businessPostcode: location.postcode,
              }))
            }
            placeholder="e.g. Sydney or 2000"
          />
        </FormField>

        <div className="grid gap-3 sm:grid-cols-3">
          <FormField label="Suburb" htmlFor="business-suburb">
            <Input
              id="business-suburb"
              value={state.businessSuburb}
              onChange={(event) =>
                updateState((previous) => ({ ...previous, businessSuburb: event.target.value }))
              }
            />
          </FormField>
          <FormField label="State" htmlFor="business-state">
            <Input
              id="business-state"
              value={state.businessState}
              onChange={(event) =>
                updateState((previous) => ({ ...previous, businessState: event.target.value }))
              }
              placeholder="NSW"
            />
          </FormField>
          <FormField label="Postcode" htmlFor="business-postcode">
            <Input
              id="business-postcode"
              value={state.businessPostcode}
              onChange={(event) =>
                updateState((previous) => ({ ...previous, businessPostcode: event.target.value }))
              }
              placeholder="2000"
            />
          </FormField>
        </div>
      </div>
    );
  }

  if (currentStep === 2) {
    return (
      <FormField label="Main trade category" htmlFor="trade-category">
        <select
          id="trade-category"
          value={state.categoryId}
          onChange={(event) =>
            updateState((previous) => ({ ...previous, categoryId: event.target.value }))
          }
          className="flex h-11 w-full rounded-xl border border-input bg-background px-3 text-sm shadow-sm outline-none focus-visible:border-primary focus-visible:ring-2 focus-visible:ring-primary/20"
        >
          <option value="">Select your main category</option>
          {categories.map((category) => (
            <option key={category.id} value={category.id}>
              {category.name}
            </option>
          ))}
        </select>
      </FormField>
    );
  }

  if (currentStep === 3) {
    return (
      <div className="space-y-4">
        <FormField label="Business name" htmlFor="business-name">
          <Input
            id="business-name"
            value={state.businessName}
            onChange={(event) =>
              updateState((previous) => ({ ...previous, businessName: event.target.value }))
            }
            placeholder="BluePipe Services"
          />
        </FormField>

        <FormField label="Business description" htmlFor="business-description">
          <textarea
            id="business-description"
            value={state.description}
            onChange={(event) =>
              updateState((previous) => ({ ...previous, description: event.target.value }))
            }
            className="min-h-32 w-full rounded-xl border border-input bg-background px-3 py-2 text-sm shadow-sm outline-none focus-visible:border-primary focus-visible:ring-2 focus-visible:ring-primary/20"
            placeholder="Tell customers what you specialize in."
          />
        </FormField>
      </div>
    );
  }

  if (currentStep === 4) {
    return (
      <div className="space-y-4">
        <FormField
          label="Primary service area"
          htmlFor="service-location"
          hint="Select your main suburb/postcode. You can add more later in profile edit."
        >
          <LocationAutocompleteInput
            id="service-location"
            value={state.serviceLocationQuery}
            onChange={(value) =>
              updateState((previous) => ({ ...previous, serviceLocationQuery: value }))
            }
            onSelect={(location: LocationSuggestion) =>
              updateState((previous) => ({
                ...previous,
                serviceLocationQuery: location.label,
                city: location.suburb,
                serviceState: location.state,
                servicePostcode: location.postcode,
              }))
            }
            placeholder="e.g. Parramatta or 2150"
          />
        </FormField>

        <div className="grid gap-3 sm:grid-cols-3">
          <FormField label="City/Suburb" htmlFor="service-city">
            <Input
              id="service-city"
              value={state.city}
              onChange={(event) =>
                updateState((previous) => ({ ...previous, city: event.target.value }))
              }
              placeholder="Sydney"
            />
          </FormField>
          <FormField label="State" htmlFor="service-state">
            <Input
              id="service-state"
              value={state.serviceState}
              onChange={(event) =>
                updateState((previous) => ({ ...previous, serviceState: event.target.value }))
              }
              placeholder="NSW"
            />
          </FormField>
          <FormField label="Postcode" htmlFor="service-postcode">
            <Input
              id="service-postcode"
              value={state.servicePostcode}
              onChange={(event) =>
                updateState((previous) => ({ ...previous, servicePostcode: event.target.value }))
              }
              placeholder="2000"
            />
          </FormField>
        </div>
      </div>
    );
  }

  if (currentStep === 5) {
    return (
      <div className="space-y-4">
        <p className="text-sm text-muted-foreground">
          We use these details to create your secure account and contact profile.
        </p>
        <div className="grid gap-3 sm:grid-cols-2">
          <FormField label="Contact name" htmlFor="contact-name">
            <Input
              id="contact-name"
              value={state.contactName}
              onChange={(event) =>
                updateState((previous) => ({ ...previous, contactName: event.target.value }))
              }
              placeholder="Alex Kim"
            />
          </FormField>
          <FormField label="Phone" htmlFor="contact-phone">
            <Input
              id="contact-phone"
              value={state.phone}
              onChange={(event) =>
                updateState((previous) => ({ ...previous, phone: event.target.value }))
              }
              placeholder="04xx xxx xxx"
            />
          </FormField>
          <FormField label="Business website (optional)" htmlFor="website">
            <Input
              id="website"
              value={state.website}
              onChange={(event) =>
                updateState((previous) => ({ ...previous, website: event.target.value }))
              }
              placeholder="https://example.com"
            />
          </FormField>
          <FormField label="Email" htmlFor="contact-email">
            <Input
              id="contact-email"
              type="email"
              value={state.email}
              onChange={(event) =>
                updateState((previous) => ({ ...previous, email: event.target.value }))
              }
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
        <p className="font-semibold text-foreground">Review your onboarding details</p>
        <SummaryRow label="Business name" value={state.businessName} />
        <SummaryRow
          label="Main category"
          value={categories.find((category) => String(category.id) === state.categoryId)?.name || "-"}
        />
        <SummaryRow
          label="Business base"
          value={`${state.businessSuburb}, ${state.businessState} ${state.businessPostcode}`.trim()}
        />
        <SummaryRow
          label="Service area"
          value={`${state.city}, ${state.serviceState} ${state.servicePostcode}`.trim()}
        />
        <SummaryRow label="Contact" value={`${state.contactName} (${state.phone})`} />
        <SummaryRow label="Email" value={state.email} />
        <p className="rounded-lg border border-primary/20 bg-primary/5 p-3 text-xs text-muted-foreground">
          Your account will be created and signed in automatically, then you can access matched
          leads and quoting in the tradie dashboard.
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

function canProceedStep(step: number, state: TradieWizardState) {
  switch (step) {
    case 1:
      return (
        state.businessSuburb.trim().length > 0 &&
        state.businessState.trim().length > 0 &&
        state.businessPostcode.trim().length > 0
      );
    case 2:
      return state.categoryId !== "";
    case 3:
      return state.businessName.trim().length > 0 && state.description.trim().length > 0;
    case 4:
      return (
        state.city.trim().length > 0 &&
        state.serviceState.trim().length > 0 &&
        state.servicePostcode.trim().length > 0
      );
    case 5:
      return (
        state.contactName.trim().length > 0 &&
        state.phone.trim().length > 0 &&
        state.email.trim().length > 0 &&
        isEmail(state.email.trim()) &&
        state.password.length >= 8 &&
        state.password === state.confirmPassword
      );
    case 6:
      return true;
    default:
      return false;
  }
}

async function ensureTradieSession({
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
      role: "tradie",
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

function isEmail(value: string) {
  return /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(value);
}
