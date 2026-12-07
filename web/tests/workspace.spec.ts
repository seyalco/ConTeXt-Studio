import { test, expect } from "@playwright/test";
const image =
  "iVBORw0KGgoAAAANSUhEUgAAAEAAAABACAIAAAAlC+aJAAAAgElEQVR4nO3aMQqDQBBA0Wzwit4hTVrFI2ibC6dLLxIewn/1LMxn2h3z9nrc2VMvcFUBWgFaAVoBWgFaAVoB2nT2wWdZ/7HHz/vYT83f/gIFaAVoBWgFaAVoBWgFaAVoBWgFaAVoBWgFaAVoBWij/0JYAVoBWgFaAVoBWgFaAdoX9bIF7fjvkEkAAAAASUVORK5CYII=";
// Tests share the isolated server; each creates its own book or uses the selected design deliberately.
async function save(page: import("@playwright/test").Page) {
  await page.getByRole("button", { name: "Save changes", exact: true }).click();
  await expect(page.getByRole("status").first()).toHaveText(
    "All changes saved",
  );
}

test("Writing is pages, not a template wizard, and page order survives reopening", async ({
  page,
}) => {
  const errors: string[] = [];
  page.on("pageerror", (e) => errors.push(e.message));
  await page.goto("/");
  await expect(
    page.getByRole("heading", { name: "Writing desk." }),
  ).toBeVisible();
  await expect(
    page.getByLabel("Add template stage", { exact: true }),
  ).toHaveCount(0);
  await expect(
    page.getByLabel("Book template", { exact: true }),
  ).not.toBeVisible();
  await page.getByRole("button", { name: "+ New book", exact: true }).click();
  const book = await page
    .getByLabel("Current book", { exact: true })
    .inputValue();
  await page.getByLabel("Page title", { exact: true }).fill("First page");
  await page
    .getByRole("textbox", { name: "Book content", exact: true })
    .fill("First content — می‌نویسم.");
  await page.getByRole("button", { name: "+ New page", exact: true }).click();
  await page.getByLabel("Page title", { exact: true }).fill("Second page");
  await page
    .getByRole("textbox", { name: "Book content", exact: true })
    .fill("Second content.");
  await page.getByLabel("Move page 2 up", { exact: true }).click();
  await save(page);
  await page.reload();
  await page.getByLabel("Current book", { exact: true }).selectOption(book);
  await expect(page.getByLabel("Page title", { exact: true })).toHaveValue(
    "Second page",
  );
  await page
    .locator(".section-row .item")
    .filter({ hasText: "First page" })
    .click();
  await expect(
    page.getByRole("textbox", { name: "Book content", exact: true }),
  ).toContainText("می‌نویسم");
  expect(errors).toEqual([]);
});

test("Template stages publish commands and support several output sizes", async ({
  page,
}) => {
  await page.goto("/");
  await page.getByRole("button", { name: /Template/, exact: false }).click();
  await page.getByRole("button", { name: /Formulas Reusable mathematical/ }).click();
  await page.getByRole("button", { name: "Add formula", exact: true }).click();
  await page.getByLabel("formula name", { exact: true }).last().fill("Energy formula");
  await page.getByRole("button", { name: /Writing/, exact: false }).click();
  await page
    .getByRole("group", { name: "Custom components", exact: true })
    .getByRole("button", { name: "Energy formula", exact: true })
    .click();
  await expect(page.locator(".doc-component").filter({ hasText: /^Energy formula$/ })).toHaveCount(1);
  await page.getByRole("button", { name: /Template/, exact: false }).click();
  await page
    .getByRole("button", { name: /Page sizes Output profiles/ })
    .click();
  await page
    .getByRole("button", { name: "Add output profile", exact: true })
    .click();
  const card = page.locator(".output-card").last();
  await card
    .getByLabel("Output profile name", { exact: true })
    .fill("Pocket edition");
  await card.locator("select").selectOption("custom");
  await page
    .getByLabel("Width for Pocket edition", { exact: true })
    .fill("120");
  await page
    .getByLabel("Height for Pocket edition", { exact: true })
    .fill("190");
  await save(page);
  await page.getByRole("button", { name: /Writing/, exact: false }).click();
  await expect(
    page
      .getByLabel("Current output", { exact: true })
      .getByRole("option", { name: "Pocket edition", exact: true }),
  ).toHaveCount(1);
  await expect(
    page.getByLabel("Width for Pocket edition", { exact: true }),
  ).toHaveCount(0);
});

test("Language entries have independent pages and exported folders", async ({
  page,
}) => {
  await page.goto("/");
  await page.getByRole("button", { name: /Template/, exact: false }).click();
  await page
    .getByRole("button", { name: /Languages Available writing entry points/ })
    .click();
  await page
    .getByRole("button", { name: "Add template language", exact: true })
    .click();
  await page.getByLabel("Language name", { exact: true }).last().fill("فارسی");
  await page.getByLabel("Language code for فارسی", { exact: true }).fill("fa");
  await page
    .getByLabel("Direction for فارسی", { exact: true })
    .selectOption("rtl");
  await page.getByRole("button", { name: /Writing/, exact: false }).click();
  await page
    .getByLabel("Add language entry", { exact: true })
    .selectOption({ label: "فارسی" });
  await page.getByLabel("Page title", { exact: true }).fill("صفحهٔ فارسی");
  await page
    .getByRole("textbox", { name: "Book content", exact: true })
    .fill("این متن فقط در مدخل فارسی است.");
  await save(page);
  await page.locator(".entry-name").filter({ hasText: "English" }).click();
  await expect(
    page.getByRole("textbox", { name: "Book content", exact: true }),
  ).not.toContainText("این متن فقط");
  await page.locator(".entry-name").filter({ hasText: "فارسی" }).click();
  await expect(
    page.getByRole("textbox", { name: "Book content", exact: true }),
  ).toContainText("این متن فقط");
  await page
    .getByRole("button", { name: "Project structure", exact: true })
    .click();
  await expect(
    page.getByRole("treeitem", { name: "section/en/body.tex", exact: true }),
  ).toBeVisible();
  await expect(
    page.getByRole("treeitem", { name: "section/fa/", exact: true }),
  ).toBeVisible();
  await expect(
    page.getByRole("treeitem", {
      name: "targets/en--reading.tex",
      exact: true,
    }),
  ).toBeVisible();
  const download = page.waitForEvent("download");
  await page
    .getByRole("button", { name: "Export project", exact: true })
    .click();
  expect((await download).suggestedFilename()).toBe("context-studio-project.zip");
});

test("Image and source insertion return to the current page without exposing setup", async ({
  page,
}) => {
  await page.goto("/");
  await page.getByRole("button", { name: "+ New book", exact: true }).click();
  await page
    .getByRole("navigation", { name: "Workspace", exact: true })
    .getByRole("button", { name: /Assets/ })
    .click();
  await page
    .getByRole("button", { name: "Files & media", exact: true })
    .click();
  await page.getByLabel("Upload image", { exact: true }).setInputFiles({
    name: "test.png",
    mimeType: "image/png",
    buffer: Buffer.from(image, "base64"),
  });
  await page.getByRole("button", { name: /test.png/ }).click();
  await page.getByLabel("Figure caption", { exact: true }).fill("A 50% image");
  await page
    .getByRole("button", { name: "Insert figure in book", exact: true })
    .click();
  await expect(page.locator(".doc-figure img")).toBeVisible();
  await page
    .getByRole("navigation", { name: "Workspace", exact: true })
    .getByRole("button", { name: /Assets/ })
    .click();
  await page
    .getByRole("button", { name: "Books & sources", exact: true })
    .click();
  await page.getByRole("button", { name: "Add source", exact: true }).click();
  await page
    .getByLabel("Source title", { exact: true })
    .fill("Research & evidence");
  await page.getByLabel("Source author", { exact: true }).fill("A. Writer");
  await page
    .getByRole("button", { name: "Insert citation in book", exact: true })
    .click();
  await expect(page.locator(".doc-citation")).toHaveText("[source]");
  await save(page);
  await page.getByRole("button", { name: "Build PDF", exact: true }).click();
  await expect(page.locator(".build-message:visible")).toContainText(
    /Bubblewrap|LMTX|prlimit|sandbox/i,
  );
});

test("Font attachments and a Persian language definition belong to the template", async ({
  page,
}) => {
  const font = Buffer.alloc(32);
  font.writeUInt32BE(0x00010000);
  font.writeUInt16BE(1, 4);
  font.write("cmap", 12);
  font.writeUInt32BE(28, 20);
  font.writeUInt32BE(4, 24);
  await page.goto("/");
  await page.getByRole("button", { name: /Template/, exact: false }).click();
  await page
    .getByRole("button", { name: /Fonts Typography and emoji/ })
    .click();
  await page.getByLabel("Upload font", { exact: true }).setInputFiles({
    name: "Fixture Persian.ttf",
    mimeType: "font/ttf",
    buffer: font,
  });
  await expect(
    page
      .locator(".font-item strong")
      .filter({ hasText: "Fixture Persian.ttf" }),
  ).toBeVisible();
  await page.getByLabel("Upload font", { exact: true }).setInputFiles({
    name: "Fixture Emoji.ttf",
    mimeType: "font/ttf",
    buffer: font,
  });
  await expect(
    page.locator(".font-item strong").filter({ hasText: "Fixture Emoji.ttf" }),
  ).toBeVisible();
  await page
    .getByText("Persian + emoji starter (AdvancedKit)", { exact: true })
    .click();
  await page
    .getByLabel("Main Persian font", { exact: true })
    .selectOption({ label: "Fixture Persian.ttf" });
  await page
    .getByLabel("Emoji fallback font", { exact: true })
    .selectOption({ label: "Fixture Emoji.ttf" });
  await page
    .getByRole("button", { name: "Create Persian template", exact: true })
    .click();
  await expect(page.getByLabel("Template name", { exact: true })).toHaveValue(
    "Persian + multilingual book",
  );
  await page
    .getByRole("button", { name: /Languages Available writing entry points/ })
    .click();
  await expect(
    page.getByLabel("Language code for فارسی", { exact: true }),
  ).toHaveValue("fa");
  await save(page);
  await page.getByRole("button", { name: /Writing/, exact: false }).click();
  await expect(
    page.locator(".entry-name").filter({ hasText: "فارسی" }),
  ).toHaveCount(1);
  await expect(page.getByLabel("Upload font", { exact: true })).toHaveCount(0);
});

test("Cover template preview is a separate design workspace", async ({
  page,
}) => {
  await page.goto("/");
  await page.getByRole("button", { name: /Template/, exact: false }).click();
  await page
    .getByRole("button", {
      name: /Cover design Cover defaults and presentation/,
    })
    .click();
  await page.getByLabel("Cover title", { exact: true }).fill("Designed cover");
  await expect(
    page.getByRole("textbox", { name: "Book content", exact: true }),
  ).not.toBeVisible();
  await expect(page.getByLabel("Cover draft", { exact: true })).toContainText(
    "Designed cover",
  );
  await page.route("**/api/build?*", async (route) => {
    expect(route.request().postDataJSON().target).toBe("template-cover");
    await route.fulfill({
      json: {
        success: false,
        log: "fixture failure",
        pdf_url: null,
        diagnostics: [],
      },
    });
  });
  await page
    .getByRole("button", { name: "Preview cover", exact: true })
    .click();
  await expect(page.locator(".build-message:visible")).toContainText(
    "Build failed",
  );
});

test("Writing and template views fit a narrow viewport and RTL interface", async ({
  page,
}) => {
  await page.setViewportSize({ width: 390, height: 844 });
  await page.goto("/");
  await expect(
    page.getByRole("heading", { name: "Writing desk." }),
  ).toBeVisible();
  expect(
    await page.evaluate(
      () => document.documentElement.scrollWidth <= innerWidth,
    ),
  ).toBe(true);
  await page.evaluate(() => (document.documentElement.dir = "rtl"));
  expect(
    await page.evaluate(
      () => document.documentElement.scrollWidth <= innerWidth,
    ),
  ).toBe(true);
  await page.getByRole("button", { name: /Template/, exact: false }).click();
  expect(
    await page.evaluate(
      () => document.documentElement.scrollWidth <= innerWidth,
    ),
  ).toBe(true);
  const stageButton = page
    .getByLabel("Template workflow", { exact: true })
    .locator(".nav-item")
    .first();
  expect(
    await stageButton.evaluate((el) =>
      parseFloat(getComputedStyle(el).fontSize),
    ),
  ).toBeGreaterThanOrEqual(12);
});

test("Workspace worlds, horizontal template stages and custom cover values persist", async ({
  page,
}) => {
  await page.goto("/");
  const worlds = page.getByRole("navigation", {
    name: "Workspace",
    exact: true,
  });
  await worlds.getByRole("button", { name: /Template/ }).click();
  const workflow = page.getByLabel("Template workflow", { exact: true });
  const buttons = workflow
    .getByRole("navigation", { name: "Template stages" })
    .locator(".nav-item");
  const first = await buttons.nth(0).boundingBox();
  const second = await buttons.nth(1).boundingBox();
  expect(
    first && second && Math.abs(first.y - second.y) < 2 && second.x > first.x,
  ).toBeTruthy();
  await workflow
    .getByRole("button", { name: /Cover design Cover defaults/ })
    .click();
  await page
    .getByLabel("New cover field key", { exact: true })
    .fill("institution");
  await page
    .getByRole("button", { name: "Add cover field", exact: true })
    .click();
  await page
    .getByLabel("Cover field institution", { exact: true })
    .fill("Template institute");
  await worlds.getByRole("button", { name: /Writing/ }).click();
  await expect(
    page.getByLabel("Template workflow", { exact: true }),
  ).toHaveCount(0);
  await page
    .getByRole("button", { name: "Book & cover details", exact: true })
    .click();
  await expect(
    page.getByLabel("Cover field institution", { exact: true }),
  ).toHaveValue("Template institute");
  await page
    .getByLabel("Cover field institution", { exact: true })
    .fill("Author institute & research");
  await save(page);
  await page.reload();
  await page
    .getByRole("button", { name: "Book & cover details", exact: true })
    .click();
  await expect(
    page.getByLabel("Cover field institution", { exact: true }),
  ).toHaveValue("Author institute & research");
  await worlds.getByRole("button", { name: /Assets/ }).click();
  await expect(page.getByLabel("Upload image", { exact: true })).toBeVisible();
  await expect(
    page.getByRole("navigation", { name: "Language pages" }),
  ).toHaveCount(0);
});

test("Returning from Assets restores the writing page", async ({ page }) => {
  await page.goto("/");
  const worlds = page.getByRole("navigation", {
    name: "Workspace",
    exact: true,
  });
  await worlds.getByRole("button", { name: /Assets/ }).click();
  await worlds.getByRole("button", { name: /Writing/ }).click();
  await expect(
    page.getByRole("textbox", { name: "Book content", exact: true }),
  ).toBeVisible();
  await expect(page.getByLabel("Upload image", { exact: true })).toHaveCount(0);
});

async function createTagFixture(page: import("@playwright/test").Page) {
  const workspace = await (await page.request.get("/api/workspace")).json();
  const id = "tags-" + Date.now();
  workspace.templates.push({
    id: id + "-design",
    name: "Conditional design",
    setups: {
      layout: "",
      typography: "\\setupbodyfont[11pt]",
      components: "",
      cover: "",
      references: "",
    },
    outputs: [
      { id: "reading", name: "Reading", paper_size: "A5", layout: "" },
      { id: "print", name: "Print", paper_size: "A4", layout: "" },
    ],
    languages: [
      {
        id: "en",
        name: "English",
        code: "en",
        direction: "ltr",
        typography: "",
      },
    ],
    workflow: ["languages", "layout", "cover"],
    author_defaults: { name: "", organization: "", email: "" },
    cover_defaults: {
      enabled: false,
      title: "",
      subtitle: "",
      author: "",
      date: "",
    },
  });
  workspace.books.push({
    id,
    title: "Conditional book",
    template_id: id + "-design",
    entries: [
      {
        id: "en",
        name: "English",
        language_id: "en",
        sections: [
          {
            id: "body",
            title: "First page",
            kind: "chapter",
            format: "structured",
            document: { type: "doc", content: [{ type: "paragraph" }] },
          },
        ],
        cover: {
          enabled: false,
          title: "",
          subtitle: "",
          author: "",
          date: "",
        },
      },
    ],
    entry_id: "en",
    output_id: "reading",
    author: { name: "", organization: "", email: "" },
  });
  const saved = await page.request.put("/api/workspace", { data: workspace });
  expect(saved.ok(), await saved.text()).toBeTruthy();
  await page.goto("/");
  await page.getByLabel("Current book", { exact: true }).selectOption(id);
  return id;
}

test("Writing language, tagged resource folders and conditional files share stable selections", async ({
  page,
}) => {
  const id = await createTagFixture(page);
  await page
    .getByRole("button", { name: "Add writing language", exact: true })
    .click();
  await page
    .getByLabel("New writing language name", { exact: true })
    .fill("فارسی");
  await page
    .getByLabel("New writing language code", { exact: true })
    .fill("fa");
  await expect(
    page.getByLabel("New writing language direction", { exact: true }),
  ).toHaveCount(0);
  await page
    .getByRole("button", {
      name: "Create language & start writing",
      exact: true,
    })
    .click();
  await expect(
    page.getByLabel("Writing language", { exact: true }),
  ).toHaveValue("fa");
  await expect(
    page.getByLabel("Compile tag: Language", { exact: true }),
  ).toHaveValue("language:fa");
  await page
    .getByRole("textbox", { name: "Book content", exact: true })
    .fill("متن فارسی");
  await page.getByLabel("Writing language", { exact: true }).selectOption("en");
  await expect(
    page.getByRole("textbox", { name: "Book content", exact: true }),
  ).not.toContainText("متن فارسی");
  await page
    .getByLabel("Compile tag: Language", { exact: true })
    .selectOption("language:fa");
  await expect(
    page.getByRole("textbox", { name: "Book content", exact: true }),
  ).toContainText("متن فارسی");
  const worlds = page.getByRole("navigation", {
    name: "Workspace",
    exact: true,
  });
  await worlds.getByRole("button", { name: /Assets/ }).click();
  await page.getByLabel("New resource folder name", { exact: true }).fill("fa");
  await page
    .getByLabel("New folder condition: Language", { exact: true })
    .selectOption("language:fa");
  await page
    .getByRole("button", { name: "Create folder", exact: true })
    .click();
  await page
    .getByLabel("New resource folder name", { exact: true })
    .fill("figures");
  await page
    .getByRole("button", { name: "Create subfolder", exact: true })
    .click();
  await page.getByLabel("Upload image", { exact: true }).setInputFiles({
    name: "fa-only.png",
    mimeType: "image/png",
    buffer: Buffer.from(image, "base64"),
  });
  await expect(
    page.getByLabel("Folder for fa-only.png", { exact: true }),
  ).toHaveValue(/.+/);
  await save(page);
  const filesBefore = await (
    await page.request.get(`/api/project/${id}`)
  ).json();
  expect(
    filesBefore.some((f: { path: string }) =>
      /^sources\/folders\/fa\/figures\/.+\.png$/.test(f.path),
    ),
  ).toBeTruthy();
  const faResources = filesBefore.find(
    (f: { path: string }) => f.path === "setups/fa-reading/resources.tex",
  );
  const enResources = filesBefore.find(
    (f: { path: string }) => f.path === "setups/en-reading/resources.tex",
  );
  expect(faResources.text).toContain("sources/folders/fa/figures");
  expect(enResources.text).not.toContain("sources/folders/fa");
  await worlds.getByRole("button", { name: /Template/ }).click();
  await page
    .getByLabel("Add tag version to cover", { exact: true })
    .selectOption("language:fa");
  await page
    .getByRole("textbox", { name: "Conditional file source", exact: true })
    .fill("% FA_COVER_VERSION");
  await page
    .getByLabel("Add tag version to cover", { exact: true })
    .selectOption("language:en");
  await page
    .getByRole("textbox", { name: "Conditional file source", exact: true })
    .fill("% EN_COVER_VERSION");
  await save(page);
  const files = await (await page.request.get(`/api/project/${id}`)).json();
  expect(
    files.find((f: { path: string }) => f.path === "setups/fa/cover.tex").text,
  ).toContain("FA_COVER_VERSION");
  expect(
    files.find((f: { path: string }) => f.path === "setups/fa/cover.tex").text,
  ).not.toContain("EN_COVER_VERSION");
  await page.reload();
  await page.getByLabel("Current book", { exact: true }).selectOption(id);
  await expect(
    page.getByLabel("Writing language", { exact: true }),
  ).toHaveValue("fa");
  await expect(
    page.getByRole("textbox", { name: "Book content", exact: true }),
  ).toContainText("متن فارسی");
});

test("Custom tag categories and AND file conditions select exact versions after tag renaming", async ({
  page,
}) => {
  const id = await createTagFixture(page);
  await page.getByRole("button", { name: "Manage tags", exact: true }).click();
  await page.getByLabel("New tag category", { exact: true }).fill("Edition");
  await page
    .getByRole("button", { name: "Add tag category", exact: true })
    .click();
  await page.getByLabel("New tag in Edition", { exact: true }).fill("Teacher");
  await page
    .getByRole("button", { name: "Add tag to Edition", exact: true })
    .click();
  await page
    .getByLabel("Compile tag: Edition", { exact: true })
    .selectOption({ label: "Teacher" });
  await page
    .getByRole("button", { name: "Close tag manager", exact: true })
    .click();
  await page
    .getByRole("navigation", { name: "Workspace", exact: true })
    .getByRole("button", { name: /Template/ })
    .click();
  await page
    .getByRole("button", { name: /Cover design Cover defaults/ })
    .click();
  await page.getByText("Add another setup file", { exact: true }).click();
  await page
    .getByLabel("New setup file name", { exact: true })
    .fill("audience");
  await page
    .getByRole("button", { name: "Create setup file", exact: true })
    .click();
  await page
    .getByRole("textbox", { name: "Conditional file source", exact: true })
    .fill("% SHARED_AUDIENCE");
  await page
    .getByLabel("Add file tag version", { exact: true })
    .selectOption({ label: "Teacher" });
  await page
    .getByLabel("File condition: Output size", { exact: true })
    .selectOption("output:print");
  await page
    .getByRole("textbox", { name: "Conditional file source", exact: true })
    .fill("% TEACHER_PRINT_AUDIENCE");
  await save(page);
  const request = await page.request.get(`/api/project/${id}`);
  expect(request.ok()).toBeTruthy();
  const files = await request.json();
  expect(
    files.find((f: { path: string }) => f.path === "targets/en--reading.tex")
      .text,
  ).toContain("setups/files/audience.tex");
  expect(
    files.find((f: { path: string }) => f.path === "targets/en--print.tex")
      .text,
  ).toContain("setups/files/print-teacher/audience.tex");
  expect(
    files.find(
      (f: { path: string }) =>
        f.path === "setups/files/print-teacher/audience.tex",
    ).text,
  ).toContain("TEACHER_PRINT_AUDIENCE");
  await page.getByRole("button", { name: "Manage tags", exact: true }).click();
  const workspace = await (await page.request.get("/api/workspace")).json();
  const design = workspace.templates.find(
    (t: { id: string }) => t.id === id + "-design",
  );
  const tag = design.tag_categories[0].tags[0];
  await page
    .getByLabel(`Tag name ${tag.id}`, { exact: true })
    .fill("Instructor");
  await save(page);
  await page.reload();
  await page.getByLabel("Current book", { exact: true }).selectOption(id);
  await expect(
    page
      .getByLabel("Compile tag: Edition", { exact: true })
      .locator("option:checked"),
  ).toHaveText("Instructor");
  await page.setViewportSize({ width: 390, height: 844 });
  expect(
    await page.evaluate(
      () => document.documentElement.scrollWidth <= innerWidth,
    ),
  ).toBeTruthy();
});

test.describe("Theme preferences", () => {
  test.use({ colorScheme: "dark" });
  test("Applies the system palette before the app module runs under the existing CSP", async ({
    page,
  }) => {
    let release!: () => void;
    const gate = new Promise<void>((resolve) => {
      release = resolve;
    });
    await page.route("**/assets/index-*.js", async (route) => {
      await gate;
      await route.continue();
    });
    try {
      await page.goto("/", { waitUntil: "commit" });
      await expect(page.locator("html")).toHaveAttribute("data-theme", "dark");
      expect(
        await page.locator("#root").evaluate((el) => el.childElementCount),
      ).toBe(0);
    } finally {
      release();
    }
    await expect(
      page.getByRole("button", { name: "Dark mode", exact: true }),
    ).toBeVisible();
  });
  test("System theme, saved preference and editor history survive theme changes", async ({
    page,
  }) => {
    const id = await createTagFixture(page);
    const root = page.locator("html");
    await expect(root).toHaveAttribute("data-theme", "dark");
    expect(
      await page
        .locator("body")
        .evaluate((el) => getComputedStyle(el).backgroundColor),
    ).toBe("rgb(19, 21, 26)");
    const toggle = page.getByRole("button", { name: "Dark mode", exact: true });
    await expect(toggle).toHaveAttribute("aria-pressed", "true");
    await expect(page.getByRole("status").first()).toHaveText(
      "All changes saved",
    );
    await toggle.click();
    await expect(root).toHaveAttribute("data-theme", "light");
    await expect(page.getByRole("status").first()).toHaveText(
      "All changes saved",
    );
    await page.reload();
    await page.getByLabel("Current book", { exact: true }).selectOption(id);
    await expect(root).toHaveAttribute("data-theme", "light");
    await page.emulateMedia({ colorScheme: "light" });
    await page.emulateMedia({ colorScheme: "dark" });
    await expect(root).toHaveAttribute("data-theme", "light");
    await page
      .getByRole("navigation", { name: "Workspace", exact: true })
      .getByRole("button", { name: /Template/ })
      .click();
    await page
      .getByRole("button", { name: /Cover design Cover defaults/ })
      .click();
    const source = page.getByRole("textbox", {
      name: "Cover design source",
      exact: true,
    });
    await source.fill("% unsaved source before theme change");
    await toggle.click();
    await expect(root).toHaveAttribute("data-theme", "dark");
    await expect(source).toHaveText("% unsaved source before theme change");
    await expect(
      source.locator("xpath=ancestor::div[contains(@class,'cm-editor')]"),
    ).toHaveCSS("background-color", "rgb(32, 35, 41)");
    await source.press("Control+z");
    await expect(source).not.toContainText(
      "unsaved source before theme change",
    );
    await page.setViewportSize({ width: 390, height: 844 });
    expect(
      await page.evaluate(
        () => document.documentElement.scrollWidth <= innerWidth,
      ),
    ).toBeTruthy();
  });
  test("Follows live system changes and works when theme storage is unavailable", async ({
    page,
  }) => {
    const errors: string[] = [];
    page.on("pageerror", (e) => errors.push(e.message));
    await page.addInitScript(() => {
      Object.defineProperty(Storage.prototype, "getItem", {
        value() {
          throw new Error("Storage disabled");
        },
      });
      Object.defineProperty(Storage.prototype, "setItem", {
        value() {
          throw new Error("Storage disabled");
        },
      });
    });
    await page.goto("/");
    await expect(page.locator("html")).toHaveAttribute("data-theme", "dark");
    await page.emulateMedia({ colorScheme: "light" });
    await expect(page.locator("html")).toHaveAttribute("data-theme", "light");
    await page.getByRole("button", { name: "Dark mode", exact: true }).click();
    await expect(page.locator("html")).toHaveAttribute("data-theme", "dark");
    await page.emulateMedia({ colorScheme: "dark" });
    await page.emulateMedia({ colorScheme: "light" });
    await expect(page.locator("html")).toHaveAttribute("data-theme", "dark");
    expect(errors).toEqual([]);
  });
});

test("Template defines General and Custom controls and editable custom content survives reopening", async ({
  page,
}) => {
  const id = await createTagFixture(page);
  const worlds = page.getByRole("navigation", {
    name: "Workspace",
    exact: true,
  });
  await worlds.getByRole("button", { name: /Template/ }).click();
  await page
    .getByRole("button", { name: "Manage components", exact: true })
    .click();
  await page
    .getByLabel("General component name bold", { exact: true })
    .fill("Emphasis");
  await page.getByLabel("Show italic in Writing", { exact: true }).uncheck();
  for (let i = 0; i < 3; i++)
    await page
      .getByLabel("Move general component bold up", { exact: true })
      .click();
  await page.getByText("bold · Output definition", { exact: true }).click();
  await page
    .getByRole("textbox", { name: "General definition bold", exact: true })
    .fill("\\underbar{#1}");
  await page.getByRole("button", { name: "Add text", exact: true }).click();
  await page.getByLabel("text name", { exact: true }).fill("Callout");
  await page
    .getByRole("textbox", { name: "text definition", exact: true })
    .fill("\\startframedtext #1\\stopframedtext");
  await worlds.getByRole("button", { name: /Writing/ }).click();
  const general = page.getByRole("group", {
    name: "General components",
    exact: true,
  });
  await expect(general.getByRole("button").first()).toHaveText("Emphasis");
  await expect(
    general.getByRole("button", { name: "Italic", exact: true }),
  ).toHaveCount(0);
  const writer = page.getByRole("textbox", {
    name: "Book content",
    exact: true,
  });
  await writer.fill("A 50% phrase");
  await writer.press("Control+a");
  await general.getByRole("button", { name: "Emphasis", exact: true }).click();
  await expect(writer.locator("strong")).toHaveText("A 50% phrase");
  await writer.press("Control+a");
  await page
    .getByRole("group", { name: "Custom components", exact: true })
    .getByRole("button", { name: "Callout", exact: true })
    .click();
  await expect(page.locator(".component-body strong")).toHaveText(
    "A 50% phrase",
  );
  await page.locator(".component-body").fill("Edited & portable callout");
  await save(page);
  const response = await page.request.get(`/api/project/${id}`);
  expect(response.ok(), await response.text()).toBeTruthy();
  const files = await response.json();
  expect(
    files.find((f: { path: string }) => f.path === "setups/general.tex").text,
  ).toContain("\\underbar{#1}");
  const pageFile = files.find(
    (f: { path: string }) =>
      /section\/en\/.+\.tex/.test(f.path) && f.path !== "section/en/cover.tex",
  );
  expect(pageFile.text).toContain(
    "Edited \\letterampersand{} portable callout",
  );
  expect(pageFile.text).not.toContain("startframedtext");
  await page.reload();
  await page.getByLabel("Current book", { exact: true }).selectOption(id);
  await expect(page.locator(".component-body")).toHaveText(
    "Edited & portable callout",
  );
  await expect(general.getByRole("button").first()).toHaveText("Emphasis");
});

test("Neutral themes keep readable text contrast without green surfaces", async ({
  page,
}) => {
  await page.goto("/");
  // The workspace arrives asynchronously and the editor panel only exists once
  // it has loaded; evaluating before that reads a null element instead of the
  // panel this test is about.
  await expect(page.locator(".editor-panel")).toBeVisible();
  for (const theme of ["light", "dark"]) {
    if ((await page.locator("html").getAttribute("data-theme")) !== theme)
      await page
        .getByRole("button", { name: "Dark mode", exact: true })
        .click();
    const values = await page.evaluate(() => {
      const rgb = (s: string) =>
        s
          .match(/[\d.]+/g)!
          .slice(0, 3)
          .map(Number);
      const luminance = (c: number[]) =>
        c
          .map((v) => {
            v /= 255;
            return v <= 0.04045 ? v / 12.92 : ((v + 0.055) / 1.055) ** 2.4;
          })
          .reduce((a, v, i) => a + v * [0.2126, 0.7152, 0.0722][i], 0);
      const body = getComputedStyle(document.body);
      const a = luminance(rgb(body.color)),
        b = luminance(rgb(body.backgroundColor));
      const panel = getComputedStyle(document.querySelector(".editor-panel")!);
      const p = luminance(rgb(panel.backgroundColor));
      return {
        background: rgb(body.backgroundColor),
        bodyContrast: (Math.max(a, b) + 0.05) / (Math.min(a, b) + 0.05),
        panelContrast: (Math.max(a, p) + 0.05) / (Math.min(a, p) + 0.05),
      };
    });
    expect(
      Math.max(...values.background) - Math.min(...values.background),
    ).toBeLessThan(10);
    expect(values.bodyContrast).toBeGreaterThan(7);
    expect(values.panelContrast).toBeGreaterThan(7);
  }
});

test("Writing navigation filters children, moves whole chapters and preserves text across levels and languages", async ({
  page,
}) => {
  await page.goto("/");
  await page.getByRole("button", { name: "+ New book", exact: true }).click();
  const book = await page
    .getByLabel("Current book", { exact: true })
    .inputValue();
  const title = page.getByLabel("Page title", { exact: true });
  await title.fill("First chapter");
  await page.getByRole("button", { name: "Add Section", exact: true }).click();
  await title.fill("First section");
  await page
    .getByRole("button", { name: "Add Subsection", exact: true })
    .click();
  await title.fill("First detail");
  await page
    .getByRole("textbox", { name: "Book content", exact: true })
    .fill("Keep this detail — می‌نویسم.");
  await page.getByRole("button", { name: "Add Section", exact: true }).click();
  await title.fill("Second section");
  await expect(
    page.getByLabel("Navigate Subsection", { exact: true }),
  ).toBeDisabled();
  await page.getByRole("button", { name: "Add Chapter", exact: true }).click();
  await title.fill("Second chapter");
  await page.getByRole("button", { name: "Add Section", exact: true }).click();
  await title.fill("Other section");
  await expect(
    page.getByLabel("Navigate Section", { exact: true }).locator("option"),
  ).toHaveText(["Choose Section", "1. Other section"]);
  await page
    .getByLabel("Navigate Chapter", { exact: true })
    .selectOption({ label: "1. First chapter" });
  await expect(
    page.getByLabel("Navigate Section", { exact: true }).locator("option"),
  ).toHaveText(["Choose Section", "1. First section", "2. Second section"]);
  await page
    .getByLabel("Navigate Section", { exact: true })
    .selectOption({ label: "1. First section" });
  await page
    .getByLabel("Navigate Subsection", { exact: true })
    .selectOption({ label: "1. First detail" });
  await expect(
    page.getByRole("textbox", { name: "Book content", exact: true }),
  ).toContainText("Keep this detail");
  await page.getByLabel("Move page 1 down", { exact: true }).click();
  await expect(
    page.getByLabel("Navigate Chapter", { exact: true }).locator("option"),
  ).toHaveText(["Choose Chapter", "1. Second chapter", "2. First chapter"]);
  await expect(
    page.getByLabel("Navigate Section", { exact: true }),
  ).toHaveValue(
    (await page
      .getByLabel("Navigate Section")
      .locator("option")
      .nth(1)
      .getAttribute("value")) as string,
  );
  await save(page);
  await page.reload();
  await page.getByLabel("Current book", { exact: true }).selectOption(book);
  await page
    .getByLabel("Navigate Chapter", { exact: true })
    .selectOption({ label: "2. First chapter" });
  await page
    .getByLabel("Navigate Section", { exact: true })
    .selectOption({ label: "1. First section" });
  await page
    .getByLabel("Navigate Subsection", { exact: true })
    .selectOption({ label: "1. First detail" });
  await expect(
    page.getByRole("textbox", { name: "Book content", exact: true }),
  ).toContainText("می‌نویسم");
  await page
    .getByRole("button", { name: "Add writing language", exact: true })
    .click();
  await page
    .getByLabel("New writing language name", { exact: true })
    .fill("French");
  await page
    .getByLabel("New writing language code", { exact: true })
    .fill("fr");
  await page
    .getByRole("button", {
      name: "Create language & start writing",
      exact: true,
    })
    .click();
  await expect(
    page.getByLabel("Navigate Chapter", { exact: true }).locator("option"),
  ).toHaveCount(2);
  await expect(
    page.getByLabel("Navigate Section", { exact: true }),
  ).toBeDisabled();
});

test("Writing level names and count persist, and removing levels keeps all page content", async ({
  page,
}) => {
  await page.goto("/");
  await page.getByRole("button", { name: "+ New book", exact: true }).click();
  const book = await page
    .getByLabel("Current book", { exact: true })
    .inputValue();
  await page
    .getByRole("button", { name: "Customize levels", exact: true })
    .click();
  await page.getByLabel("Level 1 name", { exact: true }).fill("Volume");
  await page.getByLabel("Level 2 name", { exact: true }).fill("Topic");
  await page.getByLabel("Level 3 name", { exact: true }).fill("Detail");
  await page.getByRole("button", { name: "Add level", exact: true }).click();
  await page.getByLabel("Level 4 name", { exact: true }).fill("Note");
  await page.getByRole("button", { name: "Apply levels", exact: true }).click();
  for (const name of ["Topic", "Detail", "Note"]) {
    await page
      .getByRole("button", { name: `Add ${name}`, exact: true })
      .click();
    await page.getByLabel("Page title", { exact: true }).fill(`${name} page`);
  }
  await page
    .getByRole("textbox", { name: "Book content", exact: true })
    .fill("Deep text remains editable.");
  await save(page);
  await page.reload();
  await page.getByLabel("Current book", { exact: true }).selectOption(book);
  await expect(
    page.getByLabel("Navigate Volume", { exact: true }),
  ).toBeVisible();
  await page
    .getByLabel("Navigate Topic", { exact: true })
    .selectOption({ label: "1. Topic page" });
  await page
    .getByLabel("Navigate Detail", { exact: true })
    .selectOption({ label: "1. Detail page" });
  await page
    .getByLabel("Navigate Note", { exact: true })
    .selectOption({ label: "1. Note page" });
  await expect(
    page.getByRole("textbox", { name: "Book content", exact: true }),
  ).toHaveText("Deep text remains editable.");
  await page
    .getByRole("button", { name: "Customize levels", exact: true })
    .click();
  for (let i = 0; i < 3; i++)
    await page
      .getByRole("button", { name: "Remove last level", exact: true })
      .click();
  await expect(
    page.getByRole("button", { name: "Remove last level", exact: true }),
  ).toBeDisabled();
  await page.getByLabel("Level 1 name", { exact: true }).fill("");
  await expect(
    page.getByRole("button", { name: "Apply levels", exact: true }),
  ).toBeDisabled();
  await page.getByLabel("Level 1 name", { exact: true }).fill("Page");
  await page.getByRole("button", { name: "Apply levels", exact: true }).click();
  await expect(
    page.getByLabel("Navigate Page", { exact: true }).locator("option"),
  ).toHaveCount(5);
  await expect(
    page.getByRole("textbox", { name: "Book content", exact: true }),
  ).toHaveText("Deep text remains editable.");
  await save(page);
  await page.reload();
  await page.getByLabel("Current book", { exact: true }).selectOption(book);
  await page
    .getByLabel("Navigate Page", { exact: true })
    .selectOption({ label: "4. Note page" });
  await expect(
    page.getByRole("textbox", { name: "Book content", exact: true }),
  ).toHaveText("Deep text remains editable.");
  await page.setViewportSize({ width: 390, height: 844 });
  expect(
    await page.evaluate(
      () => document.documentElement.scrollWidth <= innerWidth,
    ),
  ).toBe(true);
});

test("Existing pages can change navigation level with their descendants, independently of PDF headings", async ({
  page,
}) => {
  await page.goto("/");
  await page.getByRole("button", { name: "+ New book", exact: true }).click();
  const book = await page
    .getByLabel("Current book", { exact: true })
    .inputValue();
  await page.getByLabel("Page title", { exact: true }).fill("Root A");
  await page.getByRole("button", { name: "+ New page", exact: true }).click();
  await page.getByLabel("Page title", { exact: true }).fill("Branch B");
  await page
    .getByLabel("Page navigation level", { exact: true })
    .selectOption("2");
  await expect(
    page.getByLabel("Navigate Section", { exact: true }).locator("option"),
  ).toHaveText(["Choose Section", "1. Branch B"]);
  await expect(page.getByLabel("Page heading", { exact: true })).toHaveValue(
    "chapter",
  );
  await page
    .getByRole("button", { name: "Add Subsection", exact: true })
    .click();
  await page.getByLabel("Page title", { exact: true }).fill("Child B");
  await page
    .getByLabel("Navigate Section", { exact: true })
    .selectOption({ label: "1. Branch B" });
  await page
    .getByLabel("Page navigation level", { exact: true })
    .selectOption("1");
  await page
    .getByLabel("Navigate Section", { exact: true })
    .selectOption({ label: "1. Child B" });
  await expect(page.getByLabel("Page heading", { exact: true })).toHaveValue(
    "subsection",
  );
  await expect(
    page.getByLabel("Page navigation level", { exact: true }),
  ).toHaveValue("2");
  await page
    .getByRole("button", { name: "Customize levels", exact: true })
    .click();
  for (let i = 0; i < 5; i++)
    await page.getByRole("button", { name: "Add level", exact: true }).click();
  await expect(
    page.getByRole("button", { name: "Add level", exact: true }),
  ).toBeDisabled();
  await page.getByRole("button", { name: "Cancel", exact: true }).click();
  await expect(
    page.getByLabel("Writing navigation", { exact: true }).locator("select"),
  ).toHaveCount(3);
  await save(page);
  await page.reload();
  await page.getByLabel("Current book", { exact: true }).selectOption(book);
  await page
    .getByLabel("Navigate Chapter", { exact: true })
    .selectOption({ label: "2. Branch B" });
  await page
    .getByLabel("Navigate Section", { exact: true })
    .selectOption({ label: "1. Child B" });
  await expect(page.getByLabel("Page title", { exact: true })).toHaveValue(
    "Child B",
  );
});

test("Tag folders reuse versions, explain conflicts and create the active combination", async ({
  page,
}) => {
  const id = await createTagFixture(page);
  await page
    .getByRole("navigation", { name: "Workspace", exact: true })
    .getByRole("button", { name: /Template/ })
    .click();
  await page
    .getByRole("button", { name: /Cover design Cover defaults/ })
    .click();
  const add = page.getByLabel("Add tag version to cover", { exact: true });
  await add.selectOption("language:en");
  await expect(page.getByLabel("Editing file path")).toContainText(
    "setups/en/cover.tex",
  );
  await add.selectOption("language:en");
  await save(page);
  let ws = await (await page.request.get("/api/workspace")).json();
  let design = ws.templates.find(
    (t: { id: string }) => t.id === id + "-design",
  );
  expect(design.file_variants.cover).toHaveLength(1);
  await add.selectOption("output:reading");
  await expect(page.getByLabel("Selected file version")).toContainText(
    "Conflict:",
  );
  await page
    .getByRole("button", { name: "Add version for current tags", exact: true })
    .click();
  await expect(page.getByLabel("Editing file path")).toContainText(
    "setups/en-reading/cover.tex",
  );
  await expect(page.getByLabel("Selected file version")).not.toContainText(
    "Conflict:",
  );
  await page
    .getByLabel("File condition: Output size", { exact: true })
    .selectOption("");
  await expect(page.getByRole("alert")).toContainText("already has a version");
  await save(page);
  ws = await (await page.request.get("/api/workspace")).json();
  design = ws.templates.find((t: { id: string }) => t.id === id + "-design");
  expect(design.file_variants.cover).toHaveLength(3);
  const files = await (await page.request.get(`/api/project/${id}`)).json();
  expect(
    files.find((f: { path: string }) => f.path === "targets/en--reading.tex")
      .text,
  ).toContain("input setups/en-reading/cover.tex");
  expect(
    files.some((f: { path: string }) => f.path.startsWith("Variants/")),
  ).toBeFalsy();
  await page.screenshot({
    path: "test-results/tag-file-versions.png",
    fullPage: true,
  });
});

test("Tag starters use readable stable IDs and only unused tags can be removed", async ({
  page,
}) => {
  const id = await createTagFixture(page);
  await page.getByRole("button", { name: "Manage tags", exact: true }).click();
  await page
    .getByRole("button", { name: "Add theme tags", exact: true })
    .click();
  await expect(
    page.getByRole("button", { name: "Remove tag Screen", exact: true }),
  ).toBeEnabled();
  await page
    .getByLabel("Compile tag: Theme", { exact: true })
    .selectOption({ label: "Screen" });
  await expect(
    page.getByRole("button", { name: "Remove tag Screen", exact: true }),
  ).toBeDisabled();
  await expect(
    page.getByRole("button", { name: "Remove category Theme", exact: true }),
  ).toBeDisabled();
  await page.getByLabel("New tag in Theme", { exact: true }).fill("Extra");
  await page
    .getByRole("button", { name: "Add tag to Theme", exact: true })
    .click();
  await page
    .getByRole("button", { name: "Remove tag Extra", exact: true })
    .click();
  await save(page);
  const ws = await (await page.request.get("/api/workspace")).json();
  const design = ws.templates.find(
    (t: { id: string }) => t.id === id + "-design",
  );
  expect(design.tag_categories[0].id).toBe("theme");
  expect(
    design.tag_categories[0].tags.map((t: { id: string }) => t.id),
  ).toEqual(["screen", "printed"]);
  await page.setViewportSize({ width: 390, height: 844 });
  expect(
    await page.evaluate(
      () => document.documentElement.scrollWidth <= innerWidth,
    ),
  ).toBeTruthy();
  await page.screenshot({
    path: "test-results/tag-manager-mobile.png",
    fullPage: true,
  });
});

test("The project browser groups component owners and filters their tag folders", async ({
  page,
}) => {
  await createTagFixture(page);
  await page
    .getByRole("button", { name: "Project structure", exact: true })
    .click();
  await expect(
    page.getByRole("heading", { name: "Project folders", exact: true }),
  ).toBeVisible();
  await page
    .getByLabel("Find project file", { exact: true })
    .fill("section/en/");
  await expect(
    page.getByRole("treeitem", { name: "section/en/body.tex", exact: true }),
  ).toBeVisible();
  await expect(
    page
      .locator(".project-tree")
      .getByRole("treeitem", { name: "setups/layout.tex", exact: true }),
  ).toHaveCount(0);
  await page
    .getByLabel("Find project file", { exact: true })
    .fill("no-such-resource");
  await expect(page.locator(".project-tree")).toContainText(
    "No matching files.",
  );
});

test("Project folders persist independently and switching saves the current project", async ({
  page,
  context,
}) => {
  await page.goto("/");
  await expect(page.getByLabel("Current project", { exact: true })).toHaveValue(
    "main",
  );
  await page.getByText("Saved on this computer", { exact: true }).click();
  await expect(page.getByTestId("project-path")).toContainText(
    "/projects/main",
  );
  const original = await (await page.request.get("/api/workspace")).json();
  await page
    .getByLabel("Page title", { exact: true })
    .fill("Saved before switching projects");
  await page.getByRole("button", { name: "New project", exact: true }).click();
  await page
    .getByLabel("New project name", { exact: true })
    .fill("Independent project");
  await page
    .getByRole("button", { name: "Create project", exact: true })
    .click();
  await expect(page).toHaveURL(/project=[a-f0-9]{32}/);
  const id = new URL(page.url()).searchParams.get("project")!;
  const mainAfterSwitch = await (
    await page.request.get("/api/workspace")
  ).json();
  expect(
    mainAfterSwitch.books.some(
      (book: { entries: { sections: { title: string }[] }[] }) =>
        book.entries.some((entry) =>
          entry.sections.some(
            (section) => section.title === "Saved before switching projects",
          ),
        ),
    ),
  ).toBeTruthy();
  await expect(page.getByLabel("Current project", { exact: true })).toHaveValue(
    id,
  );
  const newWorkspace = await (
    await page.request.get(`/api/workspace?project=${id}`)
  ).json();
  expect(newWorkspace.books[0].title).toBe("Welcome to ConTeXt Studio");
  // Same book ID/revision in separate tabs must still address different stores.
  newWorkspace.books[0].title = "Only in the new project";
  const saved = await page.request.put(`/api/workspace?project=${id}`, {
    data: newWorkspace,
  });
  expect(saved.ok()).toBeTruthy();
  await page.reload();
  await expect(page.getByLabel("Current book", { exact: true })).toContainText(
    "Only in the new project",
  );
  const secondTab = await context.newPage();
  await secondTab.goto("/?project=main");
  await expect(
    secondTab.getByLabel("Current project", { exact: true }),
  ).toHaveValue("main");
  expect(
    (await (await secondTab.request.get("/api/workspace")).json()).books[0]
      .title,
  ).toBe(original.books[0].title);
  await page
    .getByLabel("Current project", { exact: true })
    .selectOption("main");
  await expect(page).toHaveURL(/project=main/);
  await page.getByLabel("Current project", { exact: true }).selectOption(id);
  await expect(page.getByLabel("Current book", { exact: true })).toContainText(
    "Only in the new project",
  );
  await secondTab.close();
});

test("Project tree expands nested folders and supports keyboard navigation", async ({
  page,
}) => {
  await page.goto("/");
  await page
    .getByRole("button", { name: "Project structure", exact: true })
    .click();
  const tree = page.getByRole("tree", { name: "Project files" });
  const file = tree.getByRole("treeitem", {
    name: "setups/layout.tex",
    exact: true,
  });
  await expect(file).toBeVisible();
  await page.getByRole("button", { name: "Collapse all", exact: true }).click();
  await expect(file).toHaveCount(0);
  const setups = tree.getByRole("treeitem", { name: "setups/", exact: true });
  await setups.focus();
  await setups.press("ArrowRight");
  await expect(setups).toHaveAttribute("aria-expanded", "true");
  await expect(file).toBeVisible();
  await setups.press("ArrowRight");
  await expect(tree.locator('[role="treeitem"]:focus')).toHaveCount(1);
  await page
    .getByLabel("Find project file", { exact: true })
    .fill("setups/layout.tex");
  await file.click();
  await expect(
    page.getByRole("heading", { name: "setups/layout.tex", exact: true }),
  ).toBeVisible();
  await expect(file).toHaveAttribute("aria-selected", "true");
  await page.getByLabel("Find project file", { exact: true }).fill("");
  await page.getByRole("button", { name: "Expand all", exact: true }).click();
  await expect(
    tree.getByRole("treeitem", { name: "main.tex", exact: true }),
  ).toBeVisible();
});

