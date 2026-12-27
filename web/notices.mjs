import { readFileSync, writeFileSync } from "node:fs";

const bundled = [
  "react",
  "react-dom",
  "scheduler",
  "lucide-react",
  "qrcode.react",
  "@fontsource-variable/space-grotesk",
  "@fontsource/ibm-plex-mono",
  "@fontsource/oxanium",
  "vite",
  "rolldown",
];
const notices = bundled.map((name) => {
  const root = "node_modules/" + name;
  const { version } = JSON.parse(readFileSync(root + "/package.json", "utf8"));
  const path = name === "vite" ? "/LICENSE.md" : "/LICENSE";
  const license = readFileSync(root + path, "utf8");
  return name + " " + version + "\n\n" + license;
});
// Keep the renderer reference credit available in a standalone dashboard.
const credits = readFileSync("../THIRD_PARTY_NOTICES.md", "utf8");
notices.push(credits);
writeFileSync("dist/assets/licenses.txt", notices.join("\n\n"));
