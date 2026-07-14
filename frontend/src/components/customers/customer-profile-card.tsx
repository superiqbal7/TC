import Link from "next/link";

import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import type { CustomerProfile } from "@/lib/api/customers";

interface CustomerProfileCardProps {
  profile: CustomerProfile | null;
}

export function CustomerProfileCard({ profile }: CustomerProfileCardProps) {
  return (
    <Card>
      <CardHeader>
        <CardTitle>Profile</CardTitle>
      </CardHeader>
      <CardContent className="space-y-3 text-sm">
        {profile ? (
          <>
            <p>
              <span className="font-medium">Name:</span> {profile.first_name} {profile.last_name}
            </p>
            <p>
              <span className="font-medium">Phone:</span> {profile.phone || "Not provided"}
            </p>
            <p>
              <span className="font-medium">Location:</span>{" "}
              {profile.suburb || profile.postcode
                ? `${profile.suburb || "-"} ${profile.postcode || ""}`.trim()
                : "Not provided"}
            </p>
            <Link href="/customer/profile" className="inline-block font-medium underline">
              Edit profile
            </Link>
          </>
        ) : (
          <>
            <p className="text-muted-foreground">
              Your customer profile is not set up yet.
            </p>
            <Link href="/customer/profile" className="inline-block font-medium underline">
              Create profile
            </Link>
          </>
        )}
      </CardContent>
    </Card>
  );
}
