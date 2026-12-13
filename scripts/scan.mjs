// Check the prospective source tree even before the first commit.
import { execFileSync, spawnSync } from "node:child_process";
import { lstatSync, readFileSync } from "node:fs";
import { fileURLToPath } from "node:url";

const cwd = fileURLToPath(new URL("../", import.meta.url));
process.chdir(cwd);
const names = execFileSync(
  "git",
  ["ls-files", "--cached", "--others", "--exclude-standard", "-z"],
  { encoding: "utf8" },
)
  .split("\0")
  .filter(Boolean);
let count = 0;
const chunks = [];
for (const name of names) {
  const stat = lstatSync(name);
  if (!stat.isFile() || stat.size > 5 * 1024 * 1024)
    throw Error("Review oversized or non-regular file " + name);
  const bytes = readFileSync(name);
  if (bytes.includes(0)) {
    if (!/^docs\/examples\/(dashboard|phone)\.png$/.test(name))
      throw Error("Review unexpected binary " + name);
    console.log("Requires visual review", name);
    continue;
  }
  // Gitleaks stdin lacks filename context. Keep scanning module paths and
  // versions but omit the standard SHA-256 field of Go checksum records.
  const input =
    name === "go.sum"
      ? Buffer.from(
          bytes.toString("utf8").replace(/ h1:[A-Za-z0-9+/]{43}=$/gm, ""),
        )
      : bytes;
  chunks.push(Buffer.from("\n"), input, Buffer.from("\n"));
  count++;
}
if (!count) throw Error("No text sources found");
console.log("Scanning", count, "working-tree text files");
const check = spawnSync(
  process.env.GITLEAKS_PATH || "gitleaks",
  ["stdin", "--redact=100", "--no-banner"],
  {
    input: Buffer.concat(chunks),
    stdio: ["pipe", "inherit", "inherit"],
    windowsHide: true,
  },
);
if (check.error) throw check.error;
process.exitCode = check.status ?? 1;
