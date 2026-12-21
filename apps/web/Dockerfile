# syntax=docker/dockerfile:1
# Smuggle backend, self-hosted: the zero-knowledge API + web dashboard using
# the filesystem storage adapter (SMUGGLE_DATA_DIR). Build context: apps/web.
#
#   docker build -t smuggle-selfhost apps/web
#   docker run -d -p 8787:8787 -v smuggle-data:/data --name smuggle smuggle-selfhost
#
# Or from the repo root: `docker compose up -d` (see docker-compose.yml).
FROM node:22-alpine AS build
WORKDIR /app
COPY package.json package-lock.json ./
RUN npm ci
COPY . .
RUN npm run build

FROM node:22-alpine
WORKDIR /app
ENV NODE_ENV=production
ENV SMUGGLE_DATA_DIR=/data
COPY package.json package-lock.json ./
RUN npm ci --omit=dev
# .next carries the compiled routes + middleware; content/ is read at request
# time by the devlog (lib/posts.ts), so it must ship with the image.
COPY --from=build /app/.next ./.next
COPY --from=build /app/content ./content
COPY --from=build /app/next.config.mjs ./next.config.mjs
EXPOSE 8787
VOLUME /data
HEALTHCHECK --interval=30s --timeout=3s --start-period=20s \
  CMD wget -q -O /dev/null "http://localhost:8787/" || exit 1
CMD ["sh", "-c", "npx next start -p ${PORT:-8787}"]