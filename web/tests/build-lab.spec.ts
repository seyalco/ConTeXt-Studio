import { test, expect } from "@playwright/test";

test("Build lab configures and tests a compiler, builds the selected variant and keeps a previous PDF on failure", async ({ page }) => {
  let savedRoot = "";
  let buildCount = 0;
  await page.route("**/api/compiler?*", async route => {
    if (route.request().method() === "PUT") {
      savedRoot = route.request().postDataJSON().root;
      return route.fulfill({ json: {ready: true, backend: "bubblewrap", configurable: true, root: savedRoot, message: "Found LMTX"} });
    }
    return route.fulfill({ json: {ready: false, backend: "bubblewrap", configurable: true, root: "/home/example/context", message: "Cannot find LMTX"} });
  });
  await page.route("**/api/compiler/test?*", route => route.fulfill({json: { success: true, log: "test compiled", pdf_url: null }}));
  await page.route("**/api/build?*", async route => {
    const body = route.request().postDataJSON();
    expect(body.target).toBe("cover");
    expect(body.output_id).toBe("print");
    buildCount++;
    await route.fulfill({ json: buildCount === 1
      ? { success: true, log: "compiled", pdf_url: "/api/pdf/welcome?target=cover", diagnostics: [] }
      : { success: false, log: "fixture error", pdf_url: null, diagnostics: [] } });
  });
  await page.goto("/");
  const worlds = page.getByRole("navigation", {name: "Workspace"});
  await worlds.getByRole("button", {name: /Build.*Outputs/}).click();
  await expect(page.getByRole("heading", {name: "Build studio."})).toBeVisible();
  await page.getByLabel("LMTX installation folder").fill("/home/example/lmtx");
  await expect(page.locator(".build-setup").getByRole("button", {name:"Build PDF",exact:true})).toBeDisabled();
  await page.getByRole("button", {name:"Save compiler folder"}).click();
  expect(savedRoot).toBe("/home/example/lmtx");
  await page.getByRole("button", {name:"Test compiler"}).click();
  await expect(page.getByText("Compiler test passed")).toBeVisible();
  await page.getByLabel("Build output size").selectOption("print");
  await page.getByLabel("Build target").selectOption("cover");
  const panel = page.locator(".build-setup");
  await panel.getByRole("button", {name:"Build PDF",exact:true}).click();
  await expect(page.getByText("PDF is ready.")).toBeVisible();
  await expect(panel.getByRole("link", {name:"Download PDF"})).toBeVisible();
  await panel.getByRole("button", {name:"Build PDF",exact:true}).click();
  await expect(page.locator(".build-lab-preview .build-message")).toContainText("Build failed");
  await expect(panel.getByRole("link", {name:"Download PDF"})).toBeVisible();
  await expect(page.locator(".build-lab-preview")).toContainText("fixture error");
});

test("Build lab is accessible on a narrow screen", async ({page}) => {
  await page.setViewportSize({width:390,height:844}); await page.goto("/");
  await page.getByRole("navigation", {name:"Workspace"}).getByRole("button", {name:/Build.*Outputs/}).click();
  await expect(page.getByLabel("Build target")).toBeVisible();
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBeTruthy();
});
