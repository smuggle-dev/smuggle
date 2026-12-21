import Link from "next/link";
import { notFound } from "next/navigation";
import { listPosts } from "@/lib/posts";

export const dynamic = "force-dynamic";

export async function generateMetadata({ params }: { params: Promise<{ slug: string }> }) {
  const { slug } = await params;
  const post = (await listPosts()).find((p) => p.slug === slug);
  return { title: post?.title ?? "Devlog" };
}

export default async function PostPage({ params }: { params: Promise<{ slug: string }> }) {
  const { slug } = await params;
  const post = (await listPosts()).find((p) => p.slug === slug);
  if (!post) notFound();
  return (
    <main className="container" style={{ maxWidth: 720 }}>
      <p style={{ marginTop: "2rem" }}>
        <Link href="/blog" className="muted">
          &larr; Devlog
        </Link>
      </p>
      <h1 style={{ marginTop: "0.5rem" }}>{post.title}</h1>
      <small className="muted">{post.date}</small>
      <article className="post-body" dangerouslySetInnerHTML={{ __html: post.bodyHtml }} />
    </main>
  );
}