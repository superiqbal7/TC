import { redirect } from "next/navigation";

interface TradieMatchLegacyDetailPageProps {
  params: Promise<{ id: string }>;
}

export default async function TradieMatchLegacyDetailPage({
  params,
}: TradieMatchLegacyDetailPageProps) {
  const { id } = await params;
  redirect(`/tradie/leads/${id}`);
}
