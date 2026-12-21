"use client";

// Starts a Creem checkout for a plan. Anonymous visitors are sent to register
// first — the checkout endpoint resolves the user server-side from the session
// cookie and never trusts a client-supplied id.
export default function PlanCheckout({ slug, label }: { slug: string; label: string }) {
  async function go() {
    const res = await fetch("/api/billing/checkout", {
      method: "POST",
      headers: { "content-type": "application/json" },
      body: JSON.stringify({ plan: slug }),
    });
    if (res.status === 401) {
      window.location.href = `/register?plan=${slug}`;
      return;
    }
    const data = (await res.json().catch(() => ({}))) as { url?: string; error?: string };
    if (data.url) window.location.href = data.url;
    else if (data.error) window.alert(data.error);
  }

  return (
    <button type="button" className="cta primary" style={{ width: "100%" }} onClick={go}>
      {label}
    </button>
  );
}