import Link from "next/link";
import { listPosts } from "@/lib/posts";

export const dynamic = "force-dynamic";

export const metadata = { title: "Devlog" };

export default async function BlogIndex() {
  const posts = await listPosts();
  return (
    <main className="container">
      <section className="hero" style={{ paddingTop: "2.5rem" }}>
        <h1>
          Devlog<span style={{ color: "var(--accent)" }}>.</span>
        </h1>
        <p>
          What shipped, what broke, what it taught us — build in public, one honest post a week.
        </p>
      </section>
      {posts.map((p) => (
        <div key={p.slug} className="faq-item">
          <h3>
            <Link href={`/blog/${p.slug}`}>{p.title}</Link>
          </h3>
          <p>{p.summary}</p>
          <small className="muted">{p.date}</small>
        </div>
      ))}
      {posts.length === 0 && <p className="muted">No posts yet — the first one is coming.</p>}
    </main>
  );
}