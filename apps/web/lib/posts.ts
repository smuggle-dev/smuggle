// The devlog lives in content/posts/*.md so publishing a post is a commit,
// not a deploy-time edit. Frontmatter is a tiny hand-rolled parser (title,
// date, summary) — posts are authored by us, so there's no need for a YAML
// dependency. Markdown renders via marked; the HTML is trusted (repo-authored
// content), which is why it goes straight into dangerouslySetInnerHTML.
import { promises as fs } from "node:fs";
import path from "node:path";
import { marked } from "marked";

const CONTENT_DIR = path.join(process.cwd(), "content", "posts");

export interface Post {
  slug: string;
  title: string;
  date: string;
  summary: string;
  bodyHtml: string;
}

function parseFrontmatter(raw: string): { meta: Record<string, string>; body: string } {
  const m = raw.match(/^---\n([\s\S]*?)\n---\n?([\s\S]*)$/);
  if (!m) return { meta: {}, body: raw };
  const meta: Record<string, string> = {};
  for (const line of m[1].split("\n")) {
    const i = line.indexOf(":");
    if (i > 0) meta[line.slice(0, i).trim()] = line.slice(i + 1).trim();
  }
  return { meta, body: m[2] };
}

export async function listPosts(): Promise<Post[]> {
  const files = (await fs.readdir(CONTENT_DIR)).filter((f) => f.endsWith(".md"));
  const posts = await Promise.all(
    files.map(async (f) => {
      const raw = await fs.readFile(path.join(CONTENT_DIR, f), "utf8");
      const { meta, body } = parseFrontmatter(raw);
      return {
        slug: f.replace(/\.md$/, ""),
        title: meta.title ?? f,
        date: meta.date ?? "",
        summary: meta.summary ?? "",
        bodyHtml: marked.parse(body) as string,
      };
    }),
  );
  return posts.sort((a, b) => (a.date < b.date ? 1 : -1));
}