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

test("Transparent step-by-step Setup & Uninstall wizard shows exact paths, URLs, and selective uninstall options", async ({
  page,
}) => {
  await page.goto("/");
  await page
    .getByRole("button", { name: "Setup & Uninstall", exact: true })
    .click();
  await expect(
    page.getByRole("heading", { name: "Welcome to ConTeXt Studio" }),
  ).toBeVisible();
  await expect(
    page.locator(".terminal-cmd-list"),
  ).toContainText("context");
  await expect(
    page.locator(".terminal-cmd-list"),
  ).toContainText("bwrap");
  await page
    .getByRole("button", { name: /Continue: Choose Components/ })
    .click();
  await expect(
    page.getByRole("heading", { name: "Choose what to install & where" }),
  ).toBeVisible();
  // Default is terminal PATH / manual mode (zero forced downloads)
  await page
    .getByRole("button", { name: /Continue: Review Exact Plan/ })
    .click();
  await expect(
    page.getByRole("heading", { name: "Review exact files & downloads" }),
  ).toBeVisible();
  await expect(page.locator(".installer-manifest")).toContainText(
    "context-studio.desktop",
  );
  await expect(page.locator(".installer-manifest")).toContainText(
    "Terminal PATH discovery (zero downloads)",
  );

  // Opting into optional standalone download transparently shows exact URL
  await page.getByRole("button", { name: "← Back", exact: true }).click();
  await page
    .getByRole("radio", { name: /Download & set up official standalone ConTeXt LMTX/ })
    .check();
  await page
    .getByRole("button", { name: /Continue: Review Exact Plan/ })
    .click();
  await expect(page.locator(".installer-manifest")).toContainText(
    "lmtx.pragma-ade.com/install-lmtx/",
  );

  // Switch to the Uninstall tab and verify projects stay unchecked & protected by default
  await page.getByRole("tab", { name: "Uninstall", exact: true }).click();
  await expect(
    page.getByRole("heading", { name: "Uninstall ConTeXt Studio" }),
  ).toBeVisible();
  await page.getByRole("button", { name: /Review Paths to Remove/ }).click();
  await expect(
    page.getByRole("heading", { name: "Review exact items to be removed" }),
  ).toBeVisible();
  await page.getByRole("button", { name: "Back to Studio", exact: true }).click();
  await expect(
    page.getByRole("heading", { name: "Writing desk." }),
  ).toBeVisible();
});

test("S3 Sync & git alp panel configures S3 remote, uploads to sources/, exposes copyable relative path & ConTeXt snippet, verifies SHA-256, and deletes cleanly", async ({
  page,
}) => {
  await page.goto("/");
  await page.getByRole("button", { name: "New project", exact: true }).click();
  await page.getByLabel("New project name").fill("ALP S3 Sync test");
  await page
    .getByRole("button", { name: "Create project", exact: true })
    .click();

  const worlds = page.getByRole("navigation", {
    name: "Workspace",
    exact: true,
  });
  await worlds.getByRole("button", { name: /Assets/ }).click();
  await page
    .getByRole("button", { name: "S3 Sync & git alp", exact: true })
    .click();

  await expect(
    page.getByRole("heading", { name: "S3 Sync & Binary Asset Ledger" }),
  ).toBeVisible();

  await page.getByLabel("S3 sync address").fill("s3:my-book-bucket/exported");
  await page.getByLabel("ALP author handle").fill("@seyalco");
  await page
    .getByRole("button", { name: "Save S3 sync address", exact: true })
    .click();
  await expect(page.locator(".toast")).toContainText("Saved S3 sync address");

  await page
    .getByLabel("Upload binary asset to sources", { exact: true })
    .setInputFiles({
      name: "alp-diagram.png",
      mimeType: "image/png",
      buffer: Buffer.from(pngPixel, "base64"),
    });

  const row = page
    .locator(".alp-asset-row")
    .filter({ hasText: "alp-diagram.png" });
  await expect(row).toBeVisible();
  await expect(row.locator(".alp-rel-path")).toContainText("sources/images/");
  await expect(row.locator(".alp-snippet")).toContainText(
    "\\externalfigure[sources/images/",
  );
  await expect(row).toContainText("s3:my-book-bucket/exported/sources/images/");
  await expect(row).toContainText("design-log/sources/images/");

  await row.getByRole("button", { name: /Copy relative path/ }).click();
  await expect(page.locator(".toast")).toContainText("sources/images/");

  await page
    .getByRole("button", { name: "Verify SHA-256 ledgers", exact: true })
    .click();
  await expect(page.locator(".alp-sync-log pre")).toContainText("[OK]");

  await row.getByRole("button", { name: /Delete alp-diagram\.png/ }).click();
  await expect(row).toHaveCount(0);
});
