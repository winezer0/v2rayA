// @vitest-environment happy-dom
import { afterEach, beforeEach, describe, expect, test } from "vitest";
import { initializeApiBasePath } from "./boot";

beforeEach(() => {
  localStorage.clear();
  history.replaceState(null, "", "/");
});

afterEach(() => {
  localStorage.clear();
  history.replaceState(null, "", "/");
});

describe("same-origin API base path", () => {
  test("uses the root when the GUI is served at the root", () => {
    history.replaceState(null, "", "/login");
    initializeApiBasePath();
    expect(localStorage.getItem("apiBasePath")).toBe("");
  });

  test("keeps the reverse-proxy path prefix", () => {
    history.replaceState(null, "", "/proxy/setting");
    localStorage.setItem("backendAddress", "/proxy");
    localStorage.setItem("token", "same-service-token");
    initializeApiBasePath();
    expect(localStorage.getItem("apiBasePath")).toBe("/proxy");
    expect(localStorage.getItem("backendAddress")).toBeNull();
    expect(localStorage.getItem("token")).toBe("same-service-token");
  });

  test("drops a token saved for a remote backend", () => {
    history.replaceState(null, "", "/login");
    localStorage.setItem("backendAddress", "https://other.example");
    localStorage.setItem("token", "remote-service-token");
    initializeApiBasePath();
    expect(localStorage.getItem("apiBasePath")).toBe("");
    expect(localStorage.getItem("backendAddress")).toBeNull();
    expect(localStorage.getItem("token")).toBeNull();
  });
});
