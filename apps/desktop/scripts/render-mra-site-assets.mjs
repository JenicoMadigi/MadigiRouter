// Renders MRA brand PNGs for the official site from the unified SVG source.
import { mkdirSync, readFileSync, writeFileSync, copyFileSync } from "node:fs";
import { join } from "node:path";
import { Resvg } from "@resvg/resvg-js";

const desktop = join(import.meta.dir, "..");
const repo = join(desktop, "..", "..");
// Official site asset directory. Override with MAR_SITE_ASSETS when the site
// checkout lives elsewhere; defaults to a repo-local build folder so the
// script is portable for contributors.
const site = process.env.MAR_SITE_ASSETS || join(repo, "build", "site-assets");
const uiIcons = join(desktop, "internal/ui/icons");
mkdirSync(site, { recursive: true });

const logo = readFileSync(join(repo, "assets/branding/astrlink-logo.svg"));
const tray = readFileSync(join(repo, "assets/branding/astrlink-menubar.svg"));

function render(source, size) {
  return new Resvg(source, { fitTo: { mode: "width", value: size } }).render().asPng();
}

writeFileSync(join(site, "mra-logo.svg"), logo);
writeFileSync(join(site, "mra-tray.svg"), tray);
for (const [name, source, size] of [
  ["mra-logo-512.png", logo, 512],
  ["mra-logo-256.png", logo, 256],
  ["mra-logo-64.png", logo, 64],
  ["mra-favicon.png", logo, 64],
  ["mra-apple-touch.png", logo, 180],
  ["mra-tray-dark.png", tray, 32],
]) {
  writeFileSync(join(site, name), render(source, size));
}
// Tray states come from the same generated client icons (sync-branding.mjs),
// so website, tray, exe and installer can never drift apart.
copyFileSync(join(uiIcons, "color-ready.png"), join(site, "mra-tray-ready.png"));
copyFileSync(
  join(uiIcons, "color-watched.png"),
  join(site, "mra-tray-watched.png"),
);
copyFileSync(join(uiIcons, "color-idle.png"), join(site, "mra-tray-idle.png"));
copyFileSync(
  join(uiIcons, "mac-ready.png"),
  join(site, "mra-tray-mac-ready.png"),
);
writeFileSync(join(site, "mra-tray-color.png"), render(logo, 32));
console.log("rendered MRA brand assets ->", site);
