import { Button } from "@/components/ui/button";
import type { AdminTradie } from "@/lib/api/admin";
import { StarRatingDisplay } from "@/components/reviews/star-rating-display";
import { FeaturedBadge } from "@/components/admin/featured-badge";
import { VerificationBadge } from "@/components/admin/verification-badge";

interface TradieModerationTableProps {
  tradies: AdminTradie[];
  actingTradieID: string | null;
  onVerify: (tradieID: string) => void;
  onReject: (tradieID: string) => void;
  onFeature: (tradieID: string) => void;
  onUnfeature: (tradieID: string) => void;
}

export function TradieModerationTable({
  tradies,
  actingTradieID,
  onVerify,
  onReject,
  onFeature,
  onUnfeature,
}: TradieModerationTableProps) {
  return (
    <div className="overflow-x-auto rounded-xl border border-border">
      <table className="min-w-full divide-y divide-border text-sm">
        <thead className="bg-muted/40">
          <tr>
            <th className="px-4 py-2.5 text-left font-semibold">Business</th>
            <th className="px-4 py-2.5 text-left font-semibold">User</th>
            <th className="px-4 py-2.5 text-left font-semibold">Verification</th>
            <th className="px-4 py-2.5 text-left font-semibold">Listing</th>
            <th className="px-4 py-2.5 text-left font-semibold">Rating</th>
            <th className="px-4 py-2.5 text-left font-semibold">Actions</th>
          </tr>
        </thead>
        <tbody className="divide-y divide-border bg-card">
          {tradies.map((tradie) => {
            const isActing = actingTradieID === tradie.id;
            return (
              <tr key={tradie.id} className="transition-colors hover:bg-muted/35">
                <td className="px-4 py-3">
                  <p className="font-semibold">{tradie.business_name}</p>
                  <p className="text-xs text-muted-foreground">{tradie.id}</p>
                </td>
                <td className="px-4 py-3">{tradie.user_email}</td>
                <td className="px-4 py-3">
                  <VerificationBadge status={tradie.verification_status} />
                </td>
                <td className="px-4 py-3">
                  <FeaturedBadge isFeatured={tradie.is_featured} />
                </td>
                <td className="px-4 py-3">
                  <div className="space-y-1">
                    <StarRatingDisplay rating={tradie.rating} />
                    <p className="text-xs text-muted-foreground">
                      {tradie.review_count} review{tradie.review_count === 1 ? "" : "s"}
                    </p>
                  </div>
                </td>
                <td className="px-4 py-3">
                  <div className="flex flex-wrap gap-2">
                    <Button
                      type="button"
                      size="sm"
                      variant="outline"
                      disabled={isActing || tradie.verification_status === "verified"}
                      onClick={() => onVerify(tradie.id)}
                    >
                      Verify
                    </Button>
                    <Button
                      type="button"
                      size="sm"
                      variant="outline"
                      disabled={isActing || tradie.verification_status === "rejected"}
                      onClick={() => onReject(tradie.id)}
                    >
                      Reject
                    </Button>
                    <Button
                      type="button"
                      size="sm"
                      variant="outline"
                      disabled={isActing || tradie.is_featured}
                      onClick={() => onFeature(tradie.id)}
                    >
                      Feature
                    </Button>
                    <Button
                      type="button"
                      size="sm"
                      variant="outline"
                      disabled={isActing || !tradie.is_featured}
                      onClick={() => onUnfeature(tradie.id)}
                    >
                      Unfeature
                    </Button>
                  </div>
                </td>
              </tr>
            );
          })}
        </tbody>
      </table>
    </div>
  );
}
