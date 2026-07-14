"use client";

import { useEffect, useState } from "react";

import { EmptyStateCard } from "@/components/feedback/empty-state-card";
import { InlineFormError } from "@/components/feedback/error-message";
import { PageLoadingIndicator } from "@/components/feedback/loading-skeleton";
import { QuoteCard } from "@/components/quotes/quote-card";
import { QuoteForm } from "@/components/quotes/quote-form";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { APIClientError } from "@/lib/api/client";
import {
  getTradieMatchQuote,
  submitQuote,
  type Quote,
  type SubmitQuoteInput,
} from "@/lib/api/quotes";

interface TradieQuotePanelProps {
  matchID: string;
  token: string;
  jobStatus: string;
  onQuoteSubmitted?: (quote: Quote) => void;
}

export function TradieQuotePanel({
  matchID,
  token,
  jobStatus,
  onQuoteSubmitted,
}: TradieQuotePanelProps) {
  const [quote, setQuote] = useState<Quote | null>(null);
  const [isLoading, setIsLoading] = useState(true);
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [successMessage, setSuccessMessage] = useState<string | null>(null);

  useEffect(() => {
    let isActive = true;

    async function loadQuote() {
      setIsLoading(true);
      setError(null);

      try {
        const response = await getTradieMatchQuote(matchID, token);
        if (!isActive) {
          return;
        }
        setQuote(response.data);
      } catch (loadError) {
        if (!isActive) {
          return;
        }

        if (loadError instanceof APIClientError && loadError.status === 404) {
          setQuote(null);
          return;
        }

        if (loadError instanceof APIClientError) {
          setError(loadError.message);
          return;
        }

        setError("Failed to load existing quote.");
      } finally {
        if (isActive) {
          setIsLoading(false);
        }
      }
    }

    loadQuote();

    return () => {
      isActive = false;
    };
  }, [matchID, token]);

  const handleSubmitQuote = async (values: SubmitQuoteInput) => {
    setIsSubmitting(true);
    setError(null);
    setSuccessMessage(null);

    try {
      const response = await submitQuote(matchID, values, token);
      setQuote(response.data);
      setSuccessMessage("Quote submitted successfully.");
      onQuoteSubmitted?.(response.data);
    } catch (submitError) {
      if (submitError instanceof APIClientError) {
        setError(submitError.message);
      } else {
        setError("Failed to submit quote.");
      }
    } finally {
      setIsSubmitting(false);
    }
  };

  return (
    <Card>
      <CardHeader>
        <CardTitle>Quote Submission</CardTitle>
      </CardHeader>
      <CardContent className="space-y-4">
        <InlineFormError message={error} />
        {successMessage ? <p className="text-sm text-emerald-600">{successMessage}</p> : null}

        {isLoading ? (
          <PageLoadingIndicator label="Loading quote state..." />
        ) : quote ? (
          <div className="space-y-3">
            <p className="text-sm text-muted-foreground">
              You already submitted a quote for this matched job.
            </p>
            <QuoteCard quote={quote} />
          </div>
        ) : jobStatus !== "open" ? (
          <EmptyStateCard
            title="Quote submission disabled"
            description="This job is no longer open for quoting."
          />
        ) : (
          <QuoteForm onSubmit={handleSubmitQuote} isSubmitting={isSubmitting} />
        )}
      </CardContent>
    </Card>
  );
}
