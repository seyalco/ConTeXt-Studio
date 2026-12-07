import { test, expect } from "@playwright/test";

const pngPixel =
  "iVBORw0KGgoAAAANSUhEUgAAAEAAAABACAIAAAAlC+aJAAAAgElEQVR4nO3aMQqDQBBA0Wzwit4hTVrFI2ibC6dLLxIewn/1LMxn2h3z9nrc2VMvcFUBWgFaAVoBWgFaAVoB2nT2wWdZ/7HHz/vYT83f/gIFaAVoBWgFaAVoBWgFaAVoBWgFaAVoBWgFaAVoBWij/0JYAVoBWgFaAVoBWgFaAdoX9bIF7fjvkEkAAAAASUVORK5CYII=";

test("Studio starter gallery creates a bilingual EN + Persian book, and unused assets can be deleted safely", async ({
  page,
}) => {
  await page.goto("/");
  await page.getByRole("button", { name: "New project", exact: true }).click();
  await page.getByLabel("New project name").fill("Studio gallery test");
  await page
    .getByRole("button", { name: "Create project", exact: true })
    .click();

  // Verify the Showcase seeded figure asset exists and is marked In use (no remove button when selected)
  const worlds = page.getByRole("navigation", {
    name: "Workspace",
    exact: true,
  });
  await worlds.getByRole("button", { name: /Assets/ }).click();
  await page
    .getByRole("button", { name: /studio-architecture\.png/ })
    .click();
  await expect(
    page.getByRole("button", { name: "Remove selected image", exact: true }),
  ).toHaveCount(0);

  // Upload an unused image, select it, and remove it cleanly
  await page.getByLabel("Upload image", { exact: true }).setInputFiles({
    name: "removable.png",
    mimeType: "image/png",
    buffer: Buffer.from(pngPixel, "base64"),
  });
  await page.getByRole("button", { name: /removable\.png/ }).click();
  await page
    .getByRole("button", { name: "Remove selected image", exact: true })
    .click();
  await expect(
    page.locator(".asset-card strong", { hasText: "removable.png" }),
  ).toHaveCount(0);

  // Open Starter Gallery and create a Bilingual EN + Persian RTL book
  await page.getByRole("button", { name: "Presets", exact: true }).click();
  await page
    .getByRole("button", { name: "Use Bilingual Studio", exact: true })
    .click();
  await expect(page.getByLabel("Current book")).toContainText(
    "Bilingual Studio Book",
  );
  await page.locator(".entry-name").filter({ hasText: "فارسی" }).click();
  await expect(page.getByLabel("Page title", { exact: true })).toHaveValue(
    /فصل اول/,
  );
  await page.getByRole("button", { name: "Save changes", exact: true }).click();
  await expect(page.locator(".save-status")).toHaveText("All changes saved");
});
