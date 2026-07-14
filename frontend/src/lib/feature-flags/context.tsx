"use client";

import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useState,
  type ReactNode,
} from "react";

import {
  getFeatureFlags,
  type FeatureFlag,
  type FeatureFlagKey,
} from "@/lib/api/feature-flags";

export const DEFAULT_FEATURE_FLAG_VALUES: Record<string, boolean> = {
  ai_job_planner: true,
  ai_maintenance_planner: false,
  instant_price_estimator: false,
  tradie_availability_heatmap: false,
  smart_quote_comparison: true,
  job_photo_ai_diagnosis: false,
  smart_lead_matching: false,
  materials_marketplace: false,
  tradie_scheduling: false,
  maintenance_plans: false,
  home_maintenance_subscription: false,
  guest_job_posting: true,
  guest_tradie_onboarding: true,
  demo_dashboards: true,
  theme_switcher: true,
  articles_resources_section: true,
  recommendations_testimonials_section: true,
};

interface FeatureFlagsState {
  byKey: Record<string, FeatureFlag>;
  isLoading: boolean;
  isError: boolean;
  refresh: () => Promise<void>;
  isEnabled: (key: string, fallback?: boolean) => boolean;
}

const FeatureFlagsContext = createContext<FeatureFlagsState | null>(null);

interface FeatureFlagsProviderProps {
  children: ReactNode;
}

export function FeatureFlagsProvider({ children }: FeatureFlagsProviderProps) {
  const [byKey, setByKey] = useState<Record<string, FeatureFlag>>({});
  const [isLoading, setIsLoading] = useState(true);
  const [isError, setIsError] = useState(false);

  const refresh = useCallback(async () => {
    setIsLoading(true);
    setIsError(false);

    try {
      const response = await getFeatureFlags();
      const nextByKey: Record<string, FeatureFlag> = {};

      for (const item of response.data.items) {
        nextByKey[item.key] = item;
      }

      setByKey(nextByKey);
    } catch {
      setIsError(true);
    } finally {
      setIsLoading(false);
    }
  }, []);

  useEffect(() => {
    void refresh();
  }, [refresh]);

  const isEnabled = useCallback(
    (key: string, fallback = false) => {
      const flag = byKey[key];
      if (flag) {
        return flag.is_enabled;
      }

      if (key in DEFAULT_FEATURE_FLAG_VALUES) {
        return DEFAULT_FEATURE_FLAG_VALUES[key];
      }

      return fallback;
    },
    [byKey]
  );

  const value = useMemo<FeatureFlagsState>(
    () => ({
      byKey,
      isLoading,
      isError,
      refresh,
      isEnabled,
    }),
    [byKey, isEnabled, isError, isLoading, refresh]
  );

  return <FeatureFlagsContext.Provider value={value}>{children}</FeatureFlagsContext.Provider>;
}

export function useFeatureFlags() {
  const context = useContext(FeatureFlagsContext);
  if (!context) {
    throw new Error("useFeatureFlags must be used within a FeatureFlagsProvider");
  }
  return context;
}

export function useFeatureFlag(key: FeatureFlagKey | string, fallback = false) {
  const { isEnabled } = useFeatureFlags();
  return isEnabled(key, fallback);
}
