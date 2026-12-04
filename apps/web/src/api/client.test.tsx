import { afterEach, expect, test, vi } from "vitest";
import { notice } from "../primitives/connection.ts";
import { get, post } from "./client.ts";

afterEach(() => vi.unstubAllGlobals());

const reply = (body: string, status: number) => vi.stubGlobal("fetch", vi.fn(async () => new Response(body, { status })));

test("a 4xx write shows the server's message", async () => {
  reply("o/r#1 is merged\n", 409);
  await expect(post("/api/verb/undo", { verb: "kill" })).rejects.toThrow("o/r#1 is merged");
});

test("a 5xx write uses the failure wording, not the body", async () => {
  reply("boom", 500);
  await expect(post("/api/verb", {})).rejects.toThrow("The server failed (500)");
});

test("a network error reads as unreachable", async () => {
  vi.stubGlobal("fetch", vi.fn(async () => Promise.reject(new TypeError("down"))));
  await expect(post("/api/verb", {})).rejects.toThrow("Could not reach the server.");
});

test("a 503 read raises the database-down notice", async () => {
  reply(JSON.stringify({ text: "Database is down." }), 503);
  await expect(get("/api/keymap")).rejects.toThrow();
  expect(notice()?.text).toBe("Database is down.");
});

test("a failed read maps the same way", async () => {
  reply("no such file", 404);
  await expect(get("/api/keymap")).rejects.toThrow("no such file");
});
