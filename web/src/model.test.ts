import { afterEach, expect, it, vi } from "vitest";
import { client, active, readable } from "./model";
import { catalog } from "./demo";
afterEach(() => vi.unstubAllGlobals());
it("keeps authorization in same-origin headers and protects POST", async () => {
  const send = vi.fn().mockResolvedValue(Response.json({}));
  vi.stubGlobal("fetch", send);
  await client("test").json("sites/s/audit", undefined, { source_job: "j" });
  expect(send).toHaveBeenCalledWith(
    "/api/v1/sites/s/audit",
    expect.objectContaining({
      method: "POST",
      redirect: "error",
      mode: "same-origin",
      headers: {
        Authorization: "Bearer test",
        "X-NetDoctor-CSRF": "1",
        "Content-Type": "application/json",
      },
      body: '{"source_job":"j"}',
    }),
  );
});
it("paginates past a full page and accepts null empty lists", async () => {
  const send = vi
    .fn()
    .mockResolvedValueOnce(Response.json(Array(100).fill(1)))
    .mockResolvedValueOnce(Response.json(null));
  vi.stubGlobal("fetch", send);
  expect(
    await client("test").list("sites", new AbortController().signal),
  ).toHaveLength(100);
  expect(send.mock.calls[1][0]).toBe("/api/v1/sites?limit=100&offset=100");
});
it("rejects error bodies and HTML fallbacks", async () => {
  vi.stubGlobal(
    "fetch",
    vi
      .fn()
      .mockResolvedValueOnce(new Response("private", { status: 403 }))
      .mockResolvedValueOnce(new Response("<html>")),
  );
  await expect(client("test").json("sites")).rejects.toThrow("Request refused");
  await expect(client("test").json("sites")).rejects.toThrow(
    "Local API unavailable",
  );
});
it("distinguishes running, partial and discovery jobs", () => {
  const job = catalog.jobs[0];
  expect(readable(job)).toBe(true);
  expect(active(job)).toBe(false);
  expect(readable({ ...job, kind: "discovery" })).toBe(false);
  expect(active({ ...job, status: "running" })).toBe(true);
});
