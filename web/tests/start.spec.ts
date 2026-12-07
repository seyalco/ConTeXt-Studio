import { test, expect } from "@playwright/test";

test("Start copy opens with visible Showcase PDF preview, guided tour, and in-stage tag creation", async ({
  page,
}) => {
  await page.goto("/");
  await page.getByRole("button", { name: "New project", exact: true }).click();
  await page.getByLabel("New project name").fill("First template walkthrough");
  await page
    .getByRole("button", { name: "Create project", exact: true })
    .click();
  await expect(page.getByLabel("Current book")).toContainText(
    "Welcome to ConTeXt Studio",
  );
  // On a fresh Showcase project, both the Welcome tour and pre-compiled PDF preview are visible immediately.
  await expect(
    page.getByText("Compiler setup needed", { exact: true }),
  ).toBeVisible();
  await expect(page.locator('iframe[title="PDF preview"]')).toHaveAttribute(
    "src",
    "/welcome.pdf",
  );
  await page
    .getByRole("button", { name: "2. Shape the design", exact: true })
    .click();
  await page.getByText("Create a tag for this file", { exact: true }).click();
  await page.getByLabel("File tag category name").fill("Audience");
  await page.getByLabel("New file tag name").fill("Teacher");
  await page
    .getByRole("button", { name: "Create tag and file version", exact: true })
    .click();
  await expect(
    page.getByLabel("Compile tag: Audience", { exact: true }),
  ).toHaveValue("teacher");
  await expect(page.getByLabel("Editing file path")).toContainText(
    "teacher/typography.tex",
  );
  await page.getByRole("button", { name: "Save changes", exact: true }).click();
  await expect(page.locator(".save-status")).toHaveText("All changes saved");
  await page.reload();
  await expect(
    page.getByLabel("Compile tag: Audience", { exact: true }),
  ).toHaveValue("teacher");
  const data = await (
    await page.request.get("/api/workspace" + new URL(page.url()).search)
  ).json();
  expect(
    data.templates[0].file_variants.typography.find((v: { tags: string[] }) =>
      v.tags.includes("teacher"),
    ).source,
  ).toContain("setupbodyfont");
  expect(data.books[0].entries[0].sections).toHaveLength(3);
});

test("Welcome opens after upgrades and a blank template starts an independent book", async ({
  page,
}) => {
  await page.goto("/");
  const sample = await page.request.get("/welcome.pdf");
  expect(sample.ok()).toBeTruthy();
  expect((await sample.body()).subarray(0, 5).toString()).toBe("%PDF-");
  await page
    .getByRole("button", { name: "Open Welcome example", exact: true })
    .click();
  await expect(page.getByLabel("Current book")).toContainText(
    "Welcome to ConTeXt Studio",
  );
  await expect(
    page
      .getByRole("group", { name: "Custom components" })
      .getByRole("button", { name: "Energy equation", exact: true }),
  ).toBeVisible();
  await page.getByRole("button", { name: /Template/, exact: false }).click();
  await page
    .getByRole("button", { name: "Create blank template", exact: true })
    .click();
  await expect(page.getByLabel("Template name")).toHaveValue(
    "Untitled template",
  );
  await page.getByRole("button", { name: "Save changes", exact: true }).click();
  await expect(page.locator(".save-status")).toHaveText("All changes saved");
  const w = await (
    await page.request.get("/api/workspace?project=welcome")
  ).json();
  expect(w.templates).toHaveLength(2);
  expect(w.books).toHaveLength(2);
  expect(w.templates[1].components || []).toHaveLength(0);
  expect(w.books[0].title).toBe("Welcome to ConTeXt Studio");
  await page.reload();
  await expect(page.getByLabel("Current book")).toContainText("Untitled book");
});
