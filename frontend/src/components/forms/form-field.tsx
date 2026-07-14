import { type ReactNode } from "react";

interface FormFieldProps {
  label: string;
  htmlFor: string;
  error?: string;
  hint?: string;
  children: ReactNode;
}

export function FormField({ label, htmlFor, error, hint, children }: FormFieldProps) {
  const hintID = `${htmlFor}-hint`;
  const errorID = `${htmlFor}-error`;

  return (
    <div className="space-y-2.5">
      <label htmlFor={htmlFor} className="text-[0.96rem] font-semibold text-foreground">
        {label}
      </label>
      {children}
      {hint && !error ? (
        <p id={hintID} className="text-sm text-muted-foreground">
          {hint}
        </p>
      ) : null}
      {error ? (
        <p
          id={errorID}
          className="rounded-lg border border-destructive/40 bg-destructive/10 px-2.5 py-1.5 text-sm text-destructive"
          role="alert"
          aria-live="polite"
        >
          {error}
        </p>
      ) : null}
    </div>
  );
}
