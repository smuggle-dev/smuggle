import "./globals.css";
import Link from "next/link";
import { currentUser } from "@/lib/session";

export const metadata = {
  metadataBase: new URL("https://www.smuggle.dev"),
  title: {
    default: "smuggle — Dropbox for devs, end-to-end encrypted",
    template: "%s — smuggle",
  },
  description:
    "Continuous, end-to-end-encrypted folder sync for developers. No repos, no commits — and .env files are synced too, encrypted. The server never sees your files or even their paths.",
  keywords: [
    "end-to-end encrypted sync",
    "dropbox for developers",
    "sync .env between computers",
    "encrypted folder sync",
    "zero-knowledge storage",
    "sync files between macs",
  ],
  openGraph: {
    type: "website",
    siteName: "smuggle",
    title: "smuggle — Dropbox for devs, end-to-end encrypted",
    description:
      "A folder just stays mirrored across your machines. .env included — encrypted, so a fresh machine is ready to run. The server is blind: ciphertext only.",
    url: "https://www.smuggle.dev",
  },
  twitter: {
    card: "summary_large_image",
    title: "smuggle — Dropbox for devs, end-to-end encrypted",
    description:
      "Continuous E2EE folder sync. No repos, no commits. .env files synced encrypted — the server never sees your files.",
  },
  robots: { index: true, follow: true },
};

export default async function RootLayout({ children }: { children: React.ReactNode }) {
  const user = await currentUser();
  return (
    <html lang="en">
      <body>
        <nav className="nav">
          <Link href="/" className="brand">
            smuggle<span className="dot">.</span>
          </Link>
          <div className="nav-links">
            <Link href="/docs">Docs</Link>
            <Link href="/pricing">Pricing</Link>
            <Link href="/blog">Devlog</Link>
            {user ? (
              <>
                <span className="muted">{user.email}</span>
                <Link href="/dashboard">Dashboard</Link>
              </>
            ) : (
              <>
                <Link href="/login">Log in</Link>
                <Link href="/register" className="cta primary" style={{ padding: "0.4rem 0.9rem" }}>
                  Sign up
                </Link>
              </>
            )}
          </div>
        </nav>
        {children}
      </body>
    </html>
  );
}
