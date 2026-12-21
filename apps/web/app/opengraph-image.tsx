import { ImageResponse } from "next/og";
import { readFileSync } from "node:fs";
import { join } from "node:path";

// Brand assets for link previews (social cards, iMessage, Discord). Generated
// at build time from the same raccoon mark the app ships with, so the OG card
// and the Dock icon are literally the same artwork.
export const alt = "smuggle — end-to-end-encrypted folder sync for developers";
export const size = { width: 1200, height: 630 };
export const contentType = "image/png";

export default function OpengraphImage() {
  // The mark is a traced SVG (black fills, for light backgrounds); recolor it
  // to the dark-mode moss accent so it reads on the dark card, then inline it
  // as a data URI so next/og can rasterize it without a network fetch.
  const svg = readFileSync(join(process.cwd(), "app", "icon.svg"), "utf8").replaceAll(
    'fill="#000000"',
    'fill="#4EA37B"',
  );
  const dataUri = `data:image/svg+xml;base64,${Buffer.from(svg).toString("base64")}`;

  return new ImageResponse(
    (
      <div
        style={{
          width: "100%",
          height: "100%",
          display: "flex",
          flexDirection: "column",
          justifyContent: "center",
          alignItems: "center",
          backgroundColor: "#15140F",
          fontFamily: "sans-serif",
        }}
      >
        <img src={dataUri} width={180} height={180} style={{ marginBottom: 32 }} />
        <div style={{ display: "flex", alignItems: "baseline", fontSize: 72, fontWeight: 700 }}>
          <span style={{ color: "#F3EFE4" }}>smuggle</span>
          <span style={{ color: "#4EA37B" }}>.</span>
        </div>
        <div style={{ marginTop: 20, fontSize: 30, color: "#A79E8C", textAlign: "center", maxWidth: 900 }}>
          End-to-end-encrypted folder sync for developers. Your .env travels too.
        </div>
      </div>
    ),
    { ...size },
  );
}