# Devlog content

Posts are plain markdown, one file per post. Publishing a post is a commit —
the site renders `content/posts/` at request time (see `lib/posts.ts`), so
there's no database and no admin UI.

## Adding a post

1. Create `content/posts/<slug>.md` (the filename **is** the URL slug:
   `/blog/<slug>`). Lowercase, hyphenated, no date prefix.
2. Start with frontmatter:

   ```
   ---
   title: The redirect that was eating our auth
   date: 2026-12-21
   summary: One sentence that would make someone click.
   ---
   ```

3. Write the post. Voice rules live in `docs/MARKETING.md`: warm and
   confident, dry humor allowed in success/empty moments, never in error
   states or anything security-critical. Engineering war stories are the
   best material — every hard bug fixed is a post.
4. Commit and push. Done.

## Rules of the road

- One post a week minimum; shipping-notes-only posts count.
- `date` is the publish date; the index sorts newest first.
- Markdown is rendered with `marked` and trusted as-is (we author it) —
  don't paste untrusted HTML into posts.
- Code blocks: use fenced blocks with a language tag.