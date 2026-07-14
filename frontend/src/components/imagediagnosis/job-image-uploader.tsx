"use client";

import { useRef, useState, type ChangeEvent } from "react";

import { InlineFormError } from "@/components/feedback/error-message";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";

interface JobImageUploaderProps {
  isUploading?: boolean;
  onUpload: (file: File) => Promise<void> | void;
}

const maxBytes = 10 * 1024 * 1024;
const allowedMimeTypes = new Set(["image/jpeg", "image/png", "image/webp"]);

export function JobImageUploader({ isUploading = false, onUpload }: JobImageUploaderProps) {
  const inputRef = useRef<HTMLInputElement | null>(null);
  const [fileName, setFileName] = useState("");
  const [error, setError] = useState<string | null>(null);

  const handleChange = async (event: ChangeEvent<HTMLInputElement>) => {
    const file = event.target.files?.[0];
    if (!file) {
      return;
    }

    setError(null);
    setFileName(file.name);

    if (!allowedMimeTypes.has(file.type)) {
      setError("Only JPG, PNG, or WEBP images are allowed.");
      return;
    }
    if (file.size > maxBytes) {
      setError("Image must be 10MB or smaller.");
      return;
    }

    await onUpload(file);
  };

  return (
    <div className="space-y-3">
      <Input
        ref={inputRef}
        type="file"
        accept="image/jpeg,image/png,image/webp"
        onChange={handleChange}
      />

      <div className="flex flex-wrap items-center gap-2">
        <Button
          type="button"
          variant="outline"
          disabled={isUploading}
          onClick={() => inputRef.current?.click()}
        >
          {isUploading ? "Uploading..." : "Choose image"}
        </Button>
        {fileName ? (
          <p className="text-xs text-muted-foreground" title={fileName}>
            Selected: {fileName}
          </p>
        ) : (
          <p className="text-xs text-muted-foreground">JPG, PNG, WEBP up to 10MB.</p>
        )}
      </div>

      <InlineFormError message={error} />
    </div>
  );
}
