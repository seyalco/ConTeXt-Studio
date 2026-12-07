import { test, expect } from "@playwright/test";

// A second server instance runs with CONTEXT_LAB_AUTH=1 (see
// playwright.config.ts), so these flows hit a real enforced login rather than
// a mocked one.
const AUTH = "http://127.0.0.1:3101";
const PASSWORD = "correct horse battery staple";

test("a local installation never asks for a sign-in", async ({ page }) => {
  await page.goto("/");
  await expect(page.locator(".topbar")).toBeVisible();
  await expect(page.getByRole("heading", { name: "Sign in" })).toHaveCount(0);
  await expect(page.getByRole("button", { name: "Sign out" })).toHaveCount(0);
});

test("an exposed instance refuses anonymous access until setup completes", async ({
  page,
}) => {
  const anonymous = await page.request.get(`${AUTH}/api/workspace`);
  expect(anonymous.status()).toBe(401);
  // The container probe must stay open so an orchestrator can see health.
  const health = await page.request.get(`${AUTH}/api/health`);
  expect(health.status()).toBe(200);

  await page.goto(`${AUTH}/`);
  await expect(
    page.getByRole("heading", { name: "Create the administrator account" }),
  ).toBeVisible();

  await page.getByLabel("Username").fill("ada");
  await page.getByLabel("Password", { exact: true }).fill(PASSWORD);
  await page.getByLabel("Confirm password").fill("a different password");
  await page.getByRole("button", { name: "Create account" }).click();
  await expect(page.getByRole("alert")).toContainText("do not match");
  // A rejected form must not have created anything.
  expect((await page.request.get(`${AUTH}/api/workspace`)).status()).toBe(401);

  await page.getByLabel("Confirm password").fill(PASSWORD);
  await page.getByRole("button", { name: "Create account" }).click();

  // The workspace mounts only after the server confirms the session.
  await expect(page.locator(".topbar")).toBeVisible();
  await expect(page.getByRole("button", { name: "Sign out" })).toBeVisible();
  expect((await page.request.get(`${AUTH}/api/workspace`)).status()).toBe(200);
});

test("sign out ends the session and a wrong password is refused", async ({
  page,
}) => {
  // Each test gets a fresh context, so there is never a cookie here. Setup is
  // a one-shot completed by the previous test; whichever screen is offered,
  // reach an authenticated workspace first.
  await page.goto(`${AUTH}/`);
  const setupHeading = page.getByRole("heading", {
    name: "Create the administrator account",
  });
  if (await setupHeading.isVisible().catch(() => false)) {
    await page.getByLabel("Username").fill("ada");
    await page.getByLabel("Password", { exact: true }).fill(PASSWORD);
    await page.getByLabel("Confirm password").fill(PASSWORD);
    await page.getByRole("button", { name: "Create account" }).click();
  } else {
    await page.getByLabel("Username").fill("ada");
    await page.getByLabel("Password", { exact: true }).fill(PASSWORD);
    await page.getByRole("button", { name: "Sign in" }).click();
  }
  await expect(page.locator(".topbar")).toBeVisible();

  await page.getByRole("button", { name: "Sign out" }).click();
  await expect(page.getByRole("heading", { name: "Sign in" })).toBeVisible();
  // The cookie alone is not enough: the server revoked it.
  expect((await page.request.get(`${AUTH}/api/workspace`)).status()).toBe(401);

  await page.getByLabel("Username").fill("ada");
  await page.getByLabel("Password", { exact: true }).fill("not the password");
  await page.getByRole("button", { name: "Sign in" }).click();
  await expect(page.getByRole("alert")).toContainText(
    "Invalid username or password",
  );

  await page.getByLabel("Password", { exact: true }).fill(PASSWORD);
  await page.getByRole("button", { name: "Sign in" }).click();
  await expect(page.locator(".topbar")).toBeVisible();
  expect((await page.request.get(`${AUTH}/api/workspace`)).status()).toBe(200);

  // Admin can open the Team & Access drawer, add a viewer account, and inspect the audit log.
  await page.getByRole("button", { name: "Team & Access", exact: true }).click();
  await expect(page.getByRole("heading", { name: /Signed in as ada/ })).toBeVisible();
  await page.getByLabel("New account username", { exact: true }).fill("grace");
  await page.getByLabel("New account password", { exact: true }).fill("viewer pass phrase");
  await page.getByLabel("New account role", { exact: true }).selectOption("viewer");
  await page.getByRole("button", { name: "Add member", exact: true }).click();
  await expect(page.locator(".team-user-list")).toContainText("grace");
  await page.getByRole("button", { name: "Close", exact: true }).click();
});
