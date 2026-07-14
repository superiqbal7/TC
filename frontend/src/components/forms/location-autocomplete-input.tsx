"use client";

import { useEffect, useState } from "react";

import { Input } from "@/components/ui/input";
import {
  localAULocationProvider,
  type LocationSearchProvider,
  type LocationSuggestion,
} from "@/lib/location";

interface LocationAutocompleteInputProps {
  id: string;
  value: string;
  placeholder?: string;
  onChange: (value: string) => void;
  onSelect: (location: LocationSuggestion) => void;
  provider?: LocationSearchProvider;
  disabled?: boolean;
}

export function LocationAutocompleteInput({
  id,
  value,
  placeholder = "Type suburb or postcode",
  onChange,
  onSelect,
  provider = localAULocationProvider,
  disabled = false,
}: LocationAutocompleteInputProps) {
  const [isOpen, setIsOpen] = useState(false);
  const [suggestions, setSuggestions] = useState<LocationSuggestion[]>([]);

  useEffect(() => {
    let isActive = true;

    async function loadSuggestions() {
      try {
        const result = await provider.search(value, 12);
        if (!isActive) {
          return;
        }
        setSuggestions(result);
      } catch {
        if (!isActive) {
          return;
        }
        setSuggestions([]);
      }
    }

    loadSuggestions();
    return () => {
      isActive = false;
    };
  }, [provider, value]);

  return (
    <div className="relative">
      <Input
        id={id}
        value={value}
        disabled={disabled}
        placeholder={placeholder}
        onFocus={() => setIsOpen(true)}
        onBlur={() => {
          window.setTimeout(() => setIsOpen(false), 120);
        }}
        onChange={(event) => {
          onChange(event.target.value);
          setIsOpen(true);
        }}
        autoComplete="off"
      />

      {isOpen && suggestions.length > 0 ? (
        <div className="absolute z-20 mt-2 max-h-72 w-full overflow-auto rounded-xl border border-border bg-popover p-1 shadow-[var(--hard-shadow)]">
          {suggestions.map((suggestion) => (
            <button
              key={suggestion.label}
              type="button"
              onMouseDown={(event) => {
                event.preventDefault();
                onChange(suggestion.label);
                onSelect(suggestion);
                setIsOpen(false);
              }}
              className="flex w-full flex-col items-start rounded-lg px-3 py-2.5 text-left transition-colors hover:bg-muted"
            >
              <span className="text-[0.98rem] font-semibold text-foreground">
                {suggestion.suburb}
              </span>
              <span className="text-sm text-muted-foreground">
                {suggestion.state} {suggestion.postcode}
              </span>
            </button>
          ))}
        </div>
      ) : null}
    </div>
  );
}
