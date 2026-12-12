// @vitest-environment happy-dom
import { flushPromises } from "@vue/test-utils";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { mountWithApp } from "@/test/mount";
import Login from "./Login.vue";

const { postLocalLogin, postLogin, postAccount, resetSession } = vi.hoisted(
  () => ({
    postLocalLogin: vi.fn(),
    postLogin: vi.fn(),
    postAccount: vi.fn(),
    resetSession: vi.fn(),
  }),
);

vi.mock("@/api", () => ({ postLocalLogin, postLogin, postAccount }));
vi.mock("@/api/errors", () => ({
  errorText: (error: unknown) =>
    error instanceof Error ? error.message : String(error),
}));
vi.mock("@/composables/useNotify", () => ({
  useNotify: () => ({ error: vi.fn() }),
}));
vi.mock("@/session", () => ({ resetSession }));

describe("LoginDialog local sign-in", () => {
  beforeEach(() => vi.clearAllMocks());

  it("shows the local option only when the backend confirms eligibility", () => {
    const eligible = mountWithApp(Login, {
      props: { first: false, localAuthAvailable: true },
    });
    expect(eligible.text()).toContain("Sign in on this device");
    expect(eligible.findAll("input")).toHaveLength(2);
    eligible.unmount();

    const ineligible = mountWithApp(Login, {
      props: { first: false, localAuthAvailable: false },
    });
    expect(ineligible.text()).not.toContain("Sign in on this device");
    expect(ineligible.text()).toContain("Username");
    expect(ineligible.text()).toContain("Password");
    ineligible.unmount();
  });

  it("shows local login failures and keeps password login available", async () => {
    postLocalLogin.mockRejectedValueOnce(new Error("request denied"));
    const wrapper = mountWithApp(Login, {
      props: { first: false, localAuthAvailable: true },
    });

    const localButton = wrapper
      .findAll("button")
      .find((button) => button.text().includes("Sign in on this device"));
    expect(localButton).toBeDefined();
    await localButton!.trigger("click");
    await flushPromises();

    await vi.waitFor(() =>
      expect(wrapper.text()).toContain("Local sign-in failed: request denied"),
    );
    expect(wrapper.text()).toContain("Login");
    expect(wrapper.text()).toContain("Username");
    expect(wrapper.text()).toContain("Password");
    wrapper.unmount();
  });

  it("starts a session with the local session token", async () => {
    postLocalLogin.mockResolvedValueOnce({ token: "local-session-token" });
    const wrapper = mountWithApp(Login, {
      props: { first: false, localAuthAvailable: true },
    });

    const localButton = wrapper
      .findAll("button")
      .find((button) => button.text().includes("Sign in on this device"));
    expect(localButton).toBeDefined();
    await localButton!.trigger("click");
    await flushPromises();

    expect(resetSession).toHaveBeenCalledWith({ token: "local-session-token" });
    expect(wrapper.emitted("close")).toHaveLength(1);
    wrapper.unmount();
  });

  it("keeps the password registration flow and does not offer local login initially", () => {
    const wrapper = mountWithApp(Login, {
      props: { first: true, localAuthAvailable: true },
    });
    expect(wrapper.text()).not.toContain("Sign in on this device");
    expect(wrapper.text()).toContain("Create an admin account first");
    wrapper.unmount();
  });
});
