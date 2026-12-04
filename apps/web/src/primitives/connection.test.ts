import { afterEach, expect, jest, test } from "bun:test";
import { flush } from "solid-js";
import { databaseDown, databaseUp, notice, reconnectDelayMs } from "./connection.ts";
import { handleStreamEvent } from "../api/stream.ts";

afterEach(() => {
  handleStreamEvent("up");
  databaseUp();
  flush();
  jest.useRealTimers();
});

test("a dead stream shows reconnecting after 3s and clears on reconnect", () => {
  jest.useFakeTimers();
  handleStreamEvent("down");
  jest.advanceTimersByTime(reconnectDelayMs - 1);
  flush();
  expect(notice()).toBeUndefined();
  jest.advanceTimersByTime(1);
  flush();
  expect(notice()?.text).toStartWith("Reconnecting");
  handleStreamEvent("up");
  flush();
  expect(notice()).toBeUndefined();
});

test("a stream that reconnects inside 3s never shows the banner", () => {
  jest.useFakeTimers();
  handleStreamEvent("down");
  handleStreamEvent("up");
  jest.advanceTimersByTime(reconnectDelayMs * 2);
  flush();
  expect(notice()).toBeUndefined();
});

test("a 503 shows the database text until a view loads", () => {
  databaseDown("Database unreachable.");
  flush();
  expect(notice()?.text).toBe("Database unreachable.");
  databaseUp();
  flush();
  expect(notice()).toBeUndefined();
});
