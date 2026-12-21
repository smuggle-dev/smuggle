import { publicPlans } from "@/lib/plans";

export const dynamic = "force-dynamic";

// Public pricing for the /pricing page. Read-only, unauthenticated: it
// exposes tier names, quotas, and Creem's prices — nothing account-scoped.
export async function GET() {
  return Response.json({ plans: await publicPlans() });
}
