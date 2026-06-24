import { redirect } from "next/navigation";
import { currentUser } from "@/lib/session";
import ActivateForm from "../components/ActivateForm";

export const dynamic = "force-dynamic";

// /activate?code=XXXX-XXXX — approve a device's login. Requires a logged-in
// browser session; sends the visitor through /login (preserving the code) first.
export default async function ActivatePage({ searchParams }: { searchParams: Promise<{ code?: string }> }) {
  const { code } = await searchParams;
  const user = await currentUser();
  if (!user) {
    const next = "/activate" + (code ? `?code=${encodeURIComponent(code)}` : "");
    redirect(`/login?next=${encodeURIComponent(next)}`);
  }
  return <ActivateForm prefill={code ?? ""} email={user.email} />;
}
