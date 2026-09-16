import "./globals.css";
import Link from "next/link";
import { currentUser } from "@/lib/session";

export const metadata = {
  title: "smuggle — Dropbox for devs",
  description: "Continuous, end-to-end-encrypted folder sync for developers",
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
