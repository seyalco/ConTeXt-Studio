import { useEffect, useMemo, useRef, useState } from "react";
import { BuildLab, type BuildTarget } from "./BuildLab";
import { StartGuide } from "./StartGuide";
import { apiURL, json, payload, request } from "./api";
import type { SessionStatus } from "./LoginScreen";
import { WritingNavigation } from "./WritingNavigation";
import {
  defaultWritingLevels,
  outlinePages,
  branchEnd,
  moveBranch,
} from "./writingOutline";
import { ComponentLibrary } from "./ComponentLibrary";
import { defaultGeneralComponents } from "./generalComponents";
import { useTheme } from "./useTheme";
import {
  SourceEditor,
  WritingEditor,
  type WritingHandle,
  type SourceHandle,
} from "./editors";
import {
  TagManager,
  StageTags,
  FileVersions,
  stageFile,
  type FileSelection,
} from "./Tags";
import { AssetFolders } from "./AssetFolders";
import { FontsPanel } from "./FontsPanel";
import { MediaPanel } from "./MediaPanel";
import { ReferencesPanel } from "./ReferencesPanel";
import { ProjectFiles } from "./ProjectFiles";
import {
  AuthorPanel,
  CoverPanel,
  OutputsPanel,
  ComponentsPanel,
} from "./StagePanels";
import { LanguagesPanel, TemplateResources } from "./TemplatePanels";
import { persianPreset } from "./persianPreset";
import { useWorkspace } from "./useWorkspace";
import { StudioTopbar } from "./features/StudioTopbar";
import { StudioSidebar, type StudioMode } from "./features/StudioSidebar";
import { PreviewPane } from "./features/PreviewPane";
import { ConflictModal } from "./features/ConflictModal";
import { TeamDrawer } from "./features/TeamDrawer";
import { InstallerWindow } from "./features/InstallerWindow";
import { AlpSyncPanel } from "./features/AlpSyncPanel";
import {
  TemplateGallery,
  buildPresetTemplateAndBook,
  type StarterPresetID,
} from "./features/TemplateGallery";
import {
  emptyDocument,
  type Asset,
  type Book,
  type DocumentNode,
  type Entry,
  type BuildResult,
  type ProjectFile,
  type Section,
  type SetupFiles,
  type Step,
  type Template,
  type Skill,
} from "./types";

const stages: Record<Step, { title: string; description: string }> = {
  components: {
    title: "Components",
    description: "General and custom building blocks",
  },
  author: { title: "Author fields", description: "Defaults for book metadata" },
  cover: {
    title: "Cover design",
    description: "Cover defaults and presentation",
  },
  references: { title: "Reference commands", description: "Citation behavior" },
  media: {
    title: "Template resources",
    description: "Files used by the design",
  },
  fonts: { title: "Fonts", description: "Typography and emoji" },
  layout: { title: "Page sizes", description: "Output profiles" },
  languages: {
    title: "Languages",
    description: "Available writing entry points",
  },
  symbols: { title: "Symbols", description: "Reusable symbols" },
  formulas: { title: "Formulas", description: "Reusable mathematical blocks" },
  metapost: { title: "MetaPost figures", description: "Reusable drawings" },
};

type WritingTab = "pages" | "references" | "media" | "details" | "fonts" | "alp";

const uid = () => crypto.randomUUID();
const errorText = (e: unknown) => (e instanceof Error ? e.message : String(e));
const emptyCover = () => ({
  enabled: false,
  title: "",
  subtitle: "",
  author: "",
  date: "",
});

function countWordsInDoc(node?: DocumentNode): number {
  if (!node) return 0;
  let total = 0;
  if (node.text) {
    const words = node.text.trim().split(/\s+/).filter(Boolean);
    total += words.length;
  }
  for (const child of node.content || []) {
    total += countWordsInDoc(child);
  }
  return total;
}

function collectDocAssetIDs(node?: DocumentNode, out = new Set<string>()) {
  if (!node) return out;
  if (node.attrs?.asset_id) out.add(node.attrs.asset_id);
  for (const child of node.content || []) collectDocAssetIDs(child, out);
  return out;
}

export function App() {
  const { theme, toggleTheme } = useTheme();
  const [toast, setToast] = useState("");
  const [session, setSession] = useState<SessionStatus>();
  const [showTeam, setShowTeam] = useState(false);
  const [showGallery, setShowGallery] = useState(false);
  const [installerView, setInstallerView] = useState<
    null | "install" | "uninstall"
  >(() => {
    const view = new URLSearchParams(window.location.search).get("view");
    if (view === "installer") return "install";
    if (view === "uninstall") return "uninstall";
    return null;
  });
  const [focusMode, setFocusMode] = useState(false);
  const [mobileNavOpen, setMobileNavOpen] = useState(false);

  const [folderID, setFolderID] = useState("*");
  const [stageSelections, setStageSelections] = useState<
    Record<string, FileSelection>
  >({});
  const [showTagManager, setShowTagManager] = useState(false);
  const [newLanguage, setNewLanguage] = useState(false);
  const [languageName, setLanguageName] = useState("");
  const [languageCode, setLanguageCode] = useState("");
  const ws = useWorkspace(setToast);
  const [mode, setMode] = useState<StudioMode>("writing");
  const [buildTarget, setBuildTarget] = useState<BuildTarget>("book");
  const [tab, setTab] = useState<WritingTab>("pages");
  const [bookID, setBookID] = useState(""),
    [sectionID, setSectionID] = useState(""),
    [stage, setStage] = useState<Step>("layout");
  const [assets, setAssets] = useState<Asset[]>([]);
  const [building, setBuilding] = useState(false),
    [exporting, setExporting] = useState(false);
  const [results, setResults] = useState<
    Record<string, BuildResult & { message: string }>
  >({});
  const [files, setFiles] = useState<ProjectFile[]>([]),
    [filesBusy, setFilesBusy] = useState(false);
  const [setupTab, setSetupTab] = useState<keyof SetupFiles>("components");
  const writer = useRef<WritingHandle>(null),
    raw = useRef<SourceHandle>(null);

  const book =
    ws.value?.books.find((b) => b.id === bookID) || ws.value?.books[0];
  const entry =
    book?.entries.find((e) => e.id === book.entry_id) || book?.entries[0];
  const section =
    entry?.sections.find((s) => s.id === sectionID) || entry?.sections[0];
  const writingLevels = book?.writing_levels?.length
    ? book.writing_levels
    : defaultWritingLevels();
  const outline = outlinePages(entry?.sections || [], writingLevels.length);
  const currentOutline = outline.find((p) => p.page.id === section?.id);
  const template = ws.value?.templates.find((t) => t.id === book?.template_id);
  const fileSelection = stageSelections[stage] || {
    file: stageFile[stage],
    version: "",
  };
  const nativeFile = fileSelection.file === stageFile[stage];
  const showNative =
    nativeFile &&
    !template?.file_variants?.[stageFile[stage]]?.some(
      (v) => v.id === fileSelection.version,
    );
  const folderAssets = assets.filter(
    (a) =>
      folderID === "*" || (template?.asset_folders?.[a.id] || "") === folderID,
  );

  const usedAssetIDs = useMemo(() => {
    const used = new Set<string>();
    for (const b of ws.value?.books || []) {
      for (const id of b.images || []) used.add(id);
      for (const e of b.entries) {
        if (e.cover.image_id) used.add(e.cover.image_id);
        for (const s of e.sections) collectDocAssetIDs(s.document, used);
      }
    }
    for (const t of ws.value?.templates || []) {
      if (t.cover_defaults.image_id) used.add(t.cover_defaults.image_id);
      for (const id of [...(t.assets || []), ...(t.images || [])]) used.add(id);
    }
    return used;
  }, [ws.value]);

  const totalAssetBytes = useMemo(
    () => assets.reduce((sum, a) => sum + a.size, 0),
    [assets],
  );

  const wordCount = useMemo(() => {
    if (!section) return 0;
    if (section.format === "structured") return countWordsInDoc(section.document);
    return (section.source || "").trim().split(/\s+/).filter(Boolean).length;
  }, [section]);

  useEffect(() => {
    setStageSelections({});
    setFolderID("*");
  }, [template?.id]);

  const target =
    mode === "build"
      ? buildTarget
      : mode === "template" && stage === "cover"
        ? "template-cover"
        : mode === "writing" && tab === "details"
          ? "cover"
          : "book";

  const sortedTags = Object.entries(book?.tags || {})
    .filter(([, v]) => Boolean(v))
    .sort(([a], [b]) => a.localeCompare(b));
  const tagsKey = JSON.stringify(Object.fromEntries(sortedTags));
  const key = book
    ? `${book.id}:${book.entry_id}:${book.output_id}:${tagsKey}:${target}`
    : "";
  const result = results[key];

  useEffect(() => {
    void json<Asset[]>("/api/assets")
      .then(setAssets)
      .catch((e) => setToast(errorText(e)));
  }, []);

  useEffect(() => {
    void json<SessionStatus>("/api/auth/session")
      .then(setSession)
      .catch(() => setSession(undefined));
  }, []);

  useEffect(() => {
    if (!toast) return;
    const timer = setTimeout(() => setToast(""), 7000);
    return () => clearTimeout(timer);
  }, [toast]);

  useEffect(() => {
    if (
      template &&
      !template.workflow.includes(stage) &&
      template.workflow.length
    )
      setStage(template.workflow[0]);
  }, [template?.id, template?.workflow, stage]);

  function editBook(patch: Partial<Book>) {
    if (book)
      ws.change((w) => ({
        ...w,
        books: w.books.map((b) => (b.id === book.id ? { ...b, ...patch } : b)),
      }));
  }
  function editEntry(patch: Partial<Entry>) {
    if (book && entry)
      editBook({
        entries: book.entries.map((e) =>
          e.id === entry.id ? { ...e, ...patch } : e,
        ),
      });
  }
  function editSection(patch: Partial<Section>) {
    if (entry && section)
      editEntry({
        sections: entry.sections.map((s) =>
          s.id === section.id
            ? { ...s, level: currentOutline?.depth || 1, ...patch }
            : s,
        ),
      });
  }
  function editTemplate(patch: Partial<Template>) {
    if (template)
      ws.change((w) => ({
        ...w,
        templates: w.templates.map((t) =>
          t.id === template.id ? { ...t, ...patch } : t,
        ),
      }));
  }
  function setSetup(key: keyof SetupFiles, value: string) {
    if (template)
      editTemplate({ setups: { ...template.setups, [key]: value } });
  }
  function chooseEntry(id: string) {
    editBook({ entry_id: id });
    setSectionID("");
    setTab(mode === "assets" ? "media" : "pages");
  }
  function newBook() {
    if (!template) return;
    const l = template.languages[0],
      id = uid(),
      page = uid();
    ws.change((w) => ({
      ...w,
      books: [
        ...w.books,
        {
          id,
          title: "Untitled book",
          template_id: template.id,
          entry_id: l.id,
          entries: [
            {
              id: l.id,
              name: l.name,
              language_id: l.id,
              sections: [
                {
                  id: page,
                  title: "Opening page",
                  kind: "chapter",
                  format: "structured",
                  document: emptyDocument(),
                },
              ],
              cover: structuredClone(template.cover_defaults || emptyCover()),
            },
          ],
          author: structuredClone(
            template.author_defaults || {
              name: "",
              organization: "",
              email: "",
            },
          ),
          output_id: template.outputs[0].id,
          references: [],
        },
      ],
    }));
    setBookID(id);
    setSectionID(page);
    setMode("writing");
    setTab("pages");
  }
  function applyPreset(kind: StarterPresetID) {
    const { template: presetTemplate, book: presetBook, firstPageID } =
      buildPresetTemplateAndBook(kind);
    ws.change((w) => ({
      ...w,
      templates: [...w.templates, presetTemplate],
      books: [...w.books, presetBook],
    }));
    setBookID(presetBook.id);
    setSectionID(firstPageID);
    setMode("writing");
    setTab("pages");
    setShowGallery(false);
  }
  function addEntry(languageID: string) {
    if (!book || !template) return;
    const l = template.languages.find((l) => l.id === languageID);
    if (!l) return;
    const page = uid();
    editBook({
      entries: [
        ...book.entries,
        {
          id: l.id,
          name: l.name,
          language_id: l.id,
          sections: [
            {
              id: page,
              title: "Opening page",
              kind: "chapter",
              format: "structured",
              document: emptyDocument(),
            },
          ],
          cover: structuredClone(template.cover_defaults || emptyCover()),
        },
      ],
      entry_id: l.id,
    });
    setSectionID(page);
    setTab(mode === "assets" ? "media" : "pages");
  }
  function createWritingLanguage() {
    if (!book || !template) return;
    const code = languageCode.trim();
    if (!/^[a-zA-Z-]{2,32}$/.test(code) || !languageName.trim()) {
      setToast("Enter a language name and a code such as fa or en.");
      return;
    }
    if (
      template.languages.some(
        (l) => l.code.toLowerCase() === code.toLowerCase(),
      )
    ) {
      setToast(
        "This language already exists. Select it from Writing language.",
      );
      return;
    }
    let id = code;
    while (template.languages.some((l) => l.id === id))
      id = code + "-" + uid().slice(0, 6);
    const page = uid();
    const language = {
      id,
      name: languageName.trim(),
      code,
      direction: "" as const,
      typography: "",
    };
    const added: Entry = {
      id,
      name: language.name,
      language_id: id,
      sections: [
        {
          id: page,
          title: "Opening page",
          kind: "chapter",
          format: "structured",
          document: emptyDocument(),
        },
      ],
      cover: structuredClone(template.cover_defaults || emptyCover()),
    };
    ws.change((w) => ({
      ...w,
      templates: w.templates.map((t) =>
        t.id === template.id
          ? { ...t, languages: [...t.languages, language] }
          : t,
      ),
      books: w.books.map((b) =>
        b.id === book.id
          ? { ...b, entries: [...b.entries, added], entry_id: id }
          : b,
      ),
    }));
    setSectionID(page);
    setTab("pages");
    setNewLanguage(false);
    setLanguageName("");
    setLanguageCode("");
  }
  function addPage(depth = 1, parent = "") {
    if (!entry || entry.sections.length >= 200) return;
    const id = uid();
    const pages = outline.map((p) => ({ ...p.page, level: p.depth }));
    const parentIndex = outline.findIndex((p) => p.page.id === parent);
    if (
      depth > 1 &&
      (parentIndex < 0 || outline[parentIndex].depth !== depth - 1)
    )
      return;
    const index = depth === 1 ? pages.length : branchEnd(outline, parentIndex);
    pages.splice(index, 0, {
      id,
      title: "Untitled page",
      level: depth,
      kind:
        depth === 1
          ? "chapter"
          : depth === 2
            ? "section"
            : depth === 3
              ? "subsection"
              : "text",
      format: "structured",
      document: emptyDocument(),
    });
    editEntry({ sections: pages });
    setSectionID(id);
    setTab("pages");
  }
  function movePage(index: number, delta: number) {
    if (entry)
      editEntry({
        sections: moveBranch(
          entry.sections,
          writingLevels.length,
          index,
          delta,
        ),
      });
  }
  function setPageLevel(depth: number) {
    if (!entry || !currentOutline) return;
    const index = outline.indexOf(currentOutline),
      end = branchEnd(outline, index);
    const delta = depth - currentOutline.depth;
    const pages = outline.map((p, i) => ({
      ...p.page,
      level:
        i >= index && i < end
          ? Math.min(writingLevels.length, p.depth + delta)
          : p.depth,
    }));
    editEntry({
      sections: outlinePages(pages, writingLevels.length).map((p) => ({
        ...p.page,
        level: p.depth,
      })),
    });
  }
  function moveStage(index: number, delta: number) {
    if (!template) return;
    const workflow = [...template.workflow],
      next = index + delta;
    if (next < 0 || next >= workflow.length) return;
    [workflow[index], workflow[next]] = [workflow[next], workflow[index]];
    editTemplate({ workflow });
  }
  function openComponents() {
    if (!template) return;
    setMode("template");
    setStage("components");
    setStageSelections((old) => ({
      ...old,
      components: { file: "components", version: "" },
    }));
    if (!template.workflow.includes("components"))
      editTemplate({ workflow: [...template.workflow, "components"] });
  }
  function hideStage(s: Step) {
    if (template)
      editTemplate({ workflow: template.workflow.filter((x) => x !== s) });
  }
  async function uploadToFolder(file: File, targetFolderID: string) {
    if (file.size > 5 * 1024 * 1024)
      throw new Error("Choose a file smaller than 5 MiB.");
    const form = new FormData();
    form.append("file", file);
    const a = await json<Asset>("/api/assets", { method: "POST", body: form });
    setAssets((old) => [...old, a]);
    if (targetFolderID && targetFolderID !== "*") {
      editTemplate({
        asset_folders: { ...template?.asset_folders, [a.id]: targetFolderID },
      });
    }
    setToast(`Uploaded ${a.name} and updated design-log/ ALP ledger.`);
  }
  function assignAssetFolder(assetID: string, nextFolderID: string) {
    if (!template) return;
    const next = { ...template.asset_folders };
    if (nextFolderID) next[assetID] = nextFolderID;
    else delete next[assetID];
    editTemplate({ asset_folders: next });
  }
  async function upload(file: File) {
    await uploadToFolder(
      file,
      mode === "assets" && folderID && folderID !== "*" ? folderID : "",
    );
  }
  async function deleteAsset(id: string) {
    await json(`/api/assets/${encodeURIComponent(id)}`, payload("DELETE", {}));
    setAssets((old) => old.filter((a) => a.id !== id));
    if (template?.asset_folders?.[id]) {
      const nextFolders = { ...template.asset_folders };
      delete nextFolders[id];
      editTemplate({ asset_folders: nextFolders });
    }
  }
  function duplicateTemplate() {
    if (!template || !book) return;
    const id = uid();
    ws.change((w) => ({
      ...w,
      templates: [
        ...w.templates,
        { ...structuredClone(template), id, name: "Untitled template" },
      ],
      books: w.books.map((b) =>
        b.id === book.id ? { ...b, template_id: id } : b,
      ),
    }));
  }
  function createBlankTemplate() {
    const id = uid(),
      newBookID = uid(),
      pageID = uid();
    const design: Template = {
      id,
      name: "Untitled template",
      workflow: ["languages", "layout", "fonts", "cover", "components"],
      languages: [
        {
          id: "en",
          name: "English",
          code: "en",
          direction: "ltr",
          typography: "",
        },
      ],
      outputs: [
        { id: "reading", name: "Reading copy", paper_size: "A5", layout: "" },
      ],
      setups: {
        layout: "\\setupwhitespace[medium]\n",
        typography: "\\setupbodyfont[modern,11pt]\n",
        components: "",
        cover: "",
        references: "",
      },
      general_components: defaultGeneralComponents(),
      components: [],
      assets: [],
      author_defaults: { name: "", organization: "", email: "" },
      cover_defaults: emptyCover(),
    };
    const draft: Book = {
      id: newBookID,
      title: "Untitled book",
      template_id: id,
      entry_id: "en",
      output_id: "reading",
      author: { name: "", organization: "", email: "" },
      entries: [
        {
          id: "en",
          name: "English",
          language_id: "en",
          cover: emptyCover(),
          sections: [
            {
              id: pageID,
              title: "Opening page",
              kind: "chapter",
              format: "structured",
              document: emptyDocument(),
            },
          ],
        },
      ],
    };
    ws.change((w) => ({
      ...w,
      templates: [...w.templates, design],
      books: [...w.books, draft],
    }));
    setBookID(newBookID);
    setSectionID(pageID);
    setMode("template");
    setStage("layout");
    setShowGallery(false);
  }
  function bindTemplate(id: string) {
    if (!book || !ws.value) return;
    const t = ws.value.templates.find((t) => t.id === id);
    if (!t) return;
    const langs = new Set(t.languages.map((l) => l.id));
    const commands = new Set((t.components || []).map((c) => c.id));
    const valid = (n: Section["document"]): boolean =>
      !n ||
      ((!["component", "component_text"].includes(n.type) ||
        commands.has(n.attrs?.component_id || "")) &&
        (n.content || []).every(valid));
    if (
      book.entries.some(
        (e) =>
          !langs.has(e.language_id) ||
          e.sections.some((s) => !valid(s.document)),
      )
    ) {
      setToast(
        "Migrate language bindings and reusable blocks before switching to this template.",
      );
      return;
    }
    editBook({ template_id: id, output_id: t.outputs[0].id, tags: {} });
  }
  function newPersian(main: string, emoji: string) {
    if (!template || !book) return;
    const id = uid();
    const fa = {
      id: template.languages.find((l) => l.code === "fa")?.id || "fa",
      name: "فارسی",
      code: "fa",
      direction: "rtl" as const,
      typography: persianPreset(main, emoji),
    };
    const languages = [...template.languages.filter((l) => l.id !== fa.id), fa];
    ws.change((w) => ({
      ...w,
      templates: [
        ...w.templates,
        {
          ...structuredClone(template),
          id,
          name: "Persian + multilingual book",
          assets: [
            ...new Set([
              ...(template.assets || []),
              main,
              ...(emoji ? [emoji] : []),
            ]),
          ],
          languages,
        },
      ],
      books: w.books.map((b) =>
        b.id === book.id ? { ...b, template_id: id } : b,
      ),
    }));
  }
  function insertFigure(a: Asset, caption: string, width: number) {
    setMode("writing");
    setTab("pages");
    requestAnimationFrame(() => {
      if (section?.format === "structured")
        writer.current?.insertFigure(a.id, caption, width);
      else {
        const safe = caption.replace(
          /[\\{}%#_$&^~]/g,
          (c) =>
            ({
              "\\": "\\letterbackslash{}",
              "{": "\\letterleftbrace{}",
              "}": "\\letterrightbrace{}",
              "%": "\\letterpercent{}",
              "#": "\\letterhash{}",
              _: "\\letterunderscore{}",
              $: "\\letterdollar{}",
              "&": "\\letterampersand{}",
              "^": "\\letterhat{}",
              "~": "\\lettertilde{}",
            })[c]!,
        );
        editBook({ images: [...new Set([...(book?.images || []), a.id])] });
        raw.current?.insert(
          `\n\\placefigure[here]{${safe}}{\\externalfigure[sources/images/${a.id}][width=${width / 100}\\textwidth]}\n`,
        );
      }
    });
  }
  function insertCitation(id: string) {
    if (section?.format !== "structured") {
      setToast("Select a structured page for citation insertion.");
      return;
    }
    setMode("writing");
    setTab("pages");
    requestAnimationFrame(() => writer.current?.insertCitation(id));
  }
  async function buildPDF() {
    if (!book || building) return;
    const savedKey = key,
      id = book.id,
      output = book.output_id,
      language = book.entry_id,
      activeTarget = target;
    setBuilding(true);
    try {
      const snapshot = await ws.save(),
        stamp = ws.count.current;
      const r = await json<BuildResult>(
        "/api/build",
        payload("POST", {
          book_id: id,
          revision: snapshot.revision,
          output_id: output,
          entry_id: language,
          target: activeTarget,
        }),
      );
      setResults((old) => ({
        ...old,
        [savedKey]: {
          ...r,
          pdf_url:
            (r.pdf_url ? apiURL(r.pdf_url) + "&_build=" + Date.now() : null) ||
            old[savedKey]?.pdf_url ||
            null,
          message: r.success
            ? stamp === ws.count.current
              ? "PDF is ready."
              : "This PDF reflects an earlier revision. Build again for current edits."
            : old[savedKey]?.pdf_url
              ? "Build failed. The previous PDF is retained."
              : "Build failed. Check the log below.",
        },
      }));
    } catch (e) {
      setResults((old) => ({
        ...old,
        [savedKey]: {
          success: false,
          log: "",
          pdf_url: old[savedKey]?.pdf_url || null,
          message: errorText(e),
        },
      }));
    } finally {
      setBuilding(false);
    }
  }

  const buildRef = useRef(buildPDF);
  buildRef.current = buildPDF;
  useEffect(() => {
    const onShortcut = (e: KeyboardEvent) => {
      if ((e.ctrlKey || e.metaKey) && e.key === "Enter") {
        e.preventDefault();
        void buildRef.current();
      }
      if ((e.ctrlKey || e.metaKey) && e.key === "\\") {
        e.preventDefault();
        setFocusMode((v) => !v);
      }
    };
    document.addEventListener("keydown", onShortcut);
    return () => document.removeEventListener("keydown", onShortcut);
  }, []);

  async function exportProject() {
    if (!book) return;
    setExporting(true);
    try {
      const snapshot = await ws.save(),
        r = await request(
          `/api/export/${book.id}?revision=${snapshot.revision}`,
        ),
        url = URL.createObjectURL(await r.blob());
      const a = document.createElement("a");
      a.href = url;
      a.download = "context-studio-project.zip";
      document.body.append(a);
      a.click();
      a.remove();
      setTimeout(() => URL.revokeObjectURL(url), 1000);
    } catch (e) {
      setToast(errorText(e));
    } finally {
      setExporting(false);
    }
  }
  async function refreshFiles() {
    if (!book) return;
    setFilesBusy(true);
    try {
      await ws.save();
      setFiles(await json<ProjectFile[]>(`/api/project/${book.id}`));
    } catch (e) {
      setToast(errorText(e));
    } finally {
      setFilesBusy(false);
    }
  }
  useEffect(() => {
    if (mode === "project") void refreshFiles();
  }, [mode, book?.id, book?.entry_id, book?.output_id, tagsKey]);

  useEffect(() => {
    if (!book) return;
    let active = true;
    for (const t of ["book", "cover", "template-cover"]) {
      const k = `${book.id}:${book.entry_id}:${book.output_id}:${tagsKey}:${t}`,
        url = `/api/pdf/${book.id}?target=${t}&output_id=${book.output_id}&entry_id=${book.entry_id}&tags=${encodeURIComponent(tagsKey)}`;
      void fetch(apiURL(url), { method: "HEAD" })
        .then((r) => {
          if (active && r.ok)
            setResults((old) => ({
              ...old,
              [k]: old[k] || {
                success: true,
                log: "",
                pdf_url: apiURL(url),
                message:
                  "Last successful output. Build again for current edits.",
              },
            }));
        })
        .catch(() => {});
    }
    return () => {
      active = false;
    };
  }, [book?.id, book?.entry_id, book?.output_id, tagsKey]);

  function editSkill(id: string, patch: Partial<Skill>) {
    ws.change((w) => ({
      ...w,
      skills: w.skills.map((s) => (s.id === id ? { ...s, ...patch } : s)),
    }));
  }

  function renderPreview(templateCover = false) {
    const cover = templateCover ? template?.cover_defaults : entry?.cover,
      author = templateCover ? template?.author_defaults : book?.author;
    return (
      <PreviewPane
        book={book}
        entryID={entry?.id}
        hasCustomTags={sortedTags.length > 0}
        target={target}
        cover={cover}
        author={author}
        building={building}
        result={result}
        onBuild={() => void buildPDF()}
        onJumpSection={(secID) => {
          setSectionID(secID);
          setMode("writing");
          setTab("pages");
        }}
        onJumpStage={(s) => {
          setMode("template");
          setStage(s);
          if (template && !template.workflow.includes(s)) {
            editTemplate({ workflow: [...template.workflow, s] });
          }
        }}
      />
    );
  }

  const heading =
    mode === "writing"
      ? "Writing desk"
      : mode === "template"
        ? template?.workflow.includes(stage)
          ? stages[stage].title
          : "Template"
        : mode === "build"
          ? "Build studio"
          : mode === "project"
            ? "Project structure"
            : mode === "assets"
              ? "Assets library"
              : "Instructions";

  const readingMinutes = Math.max(1, Math.ceil(wordCount / 200));
  const sectionFilePath = entry && section ? `section/${entry.language_id}/${section.id}.tex` : "";

  if (installerView) {
    return (
      <InstallerWindow
        initialMode={installerView}
        onOpenStudio={() => {
          setInstallerView(null);
          const url = new URL(window.location.href);
          if (url.searchParams.has("view")) {
            url.searchParams.delete("view");
            window.history.replaceState({}, "", url.pathname + url.search);
          }
        }}
      />
    );
  }

  return (
    <>
      <StudioTopbar
        theme={theme}
        toggleTheme={toggleTheme}
        saving={ws.saving}
        dirty={ws.dirty}
        loaded={Boolean(ws.value)}
        hasBook={Boolean(book)}
        building={building}
        mode={mode}
        target={target}
        focusMode={focusMode}
        onToggleFocus={() => setFocusMode((v) => !v)}
        mobileNavOpen={mobileNavOpen}
        onToggleMobileNav={() => setMobileNavOpen((v) => !v)}
        session={session}
        onOpenTeam={() => setShowTeam(true)}
        onSave={() => void ws.save().catch((e) => setToast(errorText(e)))}
        onBuild={() => {
          setBuildTarget(target);
          setMode("build");
          void buildPDF();
        }}
      />

      <div className={`shell${focusMode && mode === "writing" ? " is-focus" : ""}`}>
        <StudioSidebar
          openOnMobile={mobileNavOpen}
          onCloseMobile={() => setMobileNavOpen(false)}
          beforeSwitch={ws.save}
          disabled={!ws.value || ws.saving || building || exporting}
          onError={setToast}
          books={ws.value?.books || []}
          book={book}
          entry={entry}
          section={section}
          template={template}
          outline={outline}
          mode={mode}
          onSelectBook={(id) => {
            setBookID(id);
            setSectionID("");
            setTab(mode === "assets" ? "media" : "pages");
          }}
          onNewBook={newBook}
          onOpenGallery={() => setShowGallery(true)}
          onLanguage={(id) => {
            if (!book) return;
            const existing = book.entries.find((e) => e.language_id === id);
            if (existing) chooseEntry(existing.id);
            else addEntry(id);
          }}
          onOutput={(output_id) => editBook({ output_id })}
          onTags={(tags) => editBook({ tags })}
          onManageTags={() => setShowTagManager(!showTagManager)}
          onSelectMode={(id) => {
            setMode(id);
            if (id === "assets") setTab("media");
            if (
              id === "writing" &&
              (tab === "media" || tab === "references" || tab === "fonts")
            )
              setTab("pages");
          }}
          onSelectPage={(id) => {
            setSectionID(id);
            setTab("pages");
            setMode("writing");
          }}
          onMovePage={movePage}
          onAddPage={() => addPage()}
          onAddEntry={addEntry}
          onOpenInstaller={() => setInstallerView("install")}
        />

        <main className="main">
          <div className="main-inner">
            {book && template && (
              <StartGuide
                isShowcase={book.id === "welcome" && ws.value?.revision === 1}
                onWrite={() => {
                  setMode("writing");
                  setTab("pages");
                }}
                onDesign={() => {
                  setMode("template");
                  setStage("fonts");
                }}
                onTags={() => {
                  setShowTagManager(true);
                }}
                onOutput={() => {
                  setBuildTarget("book");
                  setMode("build");
                }}
                onOpenGallery={() => setShowGallery(true)}
              />
            )}

            {showTagManager && template && (
              <TagManager
                template={template}
                books={ws.value?.books || []}
                onChange={editTemplate}
                onClose={() => setShowTagManager(false)}
              />
            )}

            {ws.loadError && (
              <div className="notice" role="alert">
                {ws.loadError}
              </div>
            )}

            {book && entry && section && template && (
              <>
                <div className="page-head">
                  <div>
                    <div className="eyebrow">
                      {mode === "template"
                        ? "TEMPLATE STUDIO"
                        : mode === "build"
                          ? "OUTPUT WORKSPACE"
                          : "YOUR WRITING STUDIO"}
                    </div>
                    <h1>
                      {heading}
                      <span className="period">.</span>
                    </h1>
                    <p>
                      {mode === "writing"
                        ? "Create and order pages in each language. Choose a template to give them a shared design."
                        : mode === "template"
                          ? "Build the template here. Its definitions become available in the text-maker."
                          : mode === "assets"
                            ? "Collect the images, fonts and references used by your book and template."
                            : mode === "build"
                              ? "Choose a document variant, check your compiler and inspect the result."
                              : mode === "project"
                                ? "Shared setups and resources; explicit section/en and section/fa content."
                                : "Editable instructions and domain workflows for CLI & MCP agents."}
                    </p>
                  </div>
                  <div className="action-group">
                    {mode !== "build" && (
                      <select
                        aria-label="Current output"
                        className="text-input"
                        value={book.output_id}
                        onChange={(e) =>
                          editBook({ output_id: e.target.value })
                        }
                      >
                        {template.outputs.map((o) => (
                          <option key={o.id} value={o.id}>
                            {o.name}
                          </option>
                        ))}
                      </select>
                    )}
                    <button
                      className="button secondary"
                      disabled={exporting || ws.saving}
                      onClick={() => void exportProject()}
                    >
                      {exporting ? "Exporting…" : "Export project"}
                    </button>
                  </div>
                </div>

                <section hidden={mode !== "writing" && mode !== "assets"}>
                  {mode === "writing" && (
                    <div className="writing-language-picker">
                      <label>
                        Writing language
                        <select
                          aria-label="Writing language"
                          value={entry.language_id}
                          onChange={(e) => {
                            const existing = book.entries.find(
                              (v) => v.language_id === e.target.value,
                            );
                            if (existing) chooseEntry(existing.id);
                            else addEntry(e.target.value);
                          }}
                        >
                          {template.languages.map((l) => (
                            <option key={l.id} value={l.id}>
                              {l.name} ({l.code || l.id})
                            </option>
                          ))}
                        </select>
                      </label>
                      <button
                        className="button secondary"
                        onClick={() => setNewLanguage(!newLanguage)}
                      >
                        Add writing language
                      </button>
                      {newLanguage && (
                        <div className="language-create">
                          <label>
                            Language name
                            <input
                              aria-label="New writing language name"
                              value={languageName}
                              onChange={(e) => setLanguageName(e.target.value)}
                            />
                          </label>
                          <label>
                            Language code
                            <input
                              aria-label="New writing language code"
                              placeholder="fa"
                              value={languageCode}
                              onChange={(e) => setLanguageCode(e.target.value)}
                            />
                          </label>
                          <p className="helper">
                            Direction is bound in Template → Languages using the
                            shared LTR or RTL setup.
                          </p>
                          <button
                            className="button primary"
                            onClick={createWritingLanguage}
                          >
                            Create language &amp; start writing
                          </button>
                        </div>
                      )}
                      <div
                        className="language-tabs tabs"
                        role="group"
                        aria-label="Writing languages"
                      >
                        {book.entries.map((e) => (
                          <button
                            key={e.id}
                            className={`tab entry-name${entry.id === e.id ? " active" : ""}`}
                            aria-pressed={entry.id === e.id}
                            onClick={() => chooseEntry(e.id)}
                          >
                            {e.name}
                          </button>
                        ))}
                      </div>
                    </div>
                  )}

                  {mode === "writing" && (
                    <WritingNavigation
                      key={book.id}
                      levels={writingLevels}
                      pages={entry.sections}
                      selected={section.id}
                      onSelect={(id) => {
                        setSectionID(id);
                        setTab("pages");
                      }}
                      onAdd={addPage}
                      onLevels={(levels) => {
                        editBook({
                          writing_levels: levels,
                          entries: book.entries.map((e) => ({
                            ...e,
                            sections: outlinePages(
                              e.sections,
                              levels.length,
                            ).map((p) => ({ ...p.page, level: p.depth })),
                          })),
                        });
                      }}
                    />
                  )}

                  <div
                    className="tabs writing-tabs"
                    role="group"
                    aria-label="Writing views"
                  >
                    {(mode === "assets"
                      ? (["media", "fonts", "alp", "references"] as const)
                      : (["pages", "details"] as const)
                    ).map((t) => (
                      <button
                        className={`tab${tab === t ? " active" : ""}`}
                        key={t}
                        onClick={() => setTab(t)}
                      >
                        {t === "pages"
                          ? "Text-maker"
                          : t === "references"
                            ? "Books & sources"
                            : t === "media"
                              ? "Files & media"
                              : t === "fonts"
                                ? "Fonts"
                                : t === "alp"
                                  ? "S3 Sync & git alp"
                                  : "Book & cover details"}
                      </button>
                    ))}
                  </div>

                  {mode === "assets" &&
                    tab !== "references" &&
                    tab !== "alp" && (
                      <AssetFolders
                        template={template}
                        assets={assets}
                        selected={folderID}
                        onSelect={setFolderID}
                        onChange={editTemplate}
                      />
                    )}

                  <div
                    hidden={tab !== "pages"}
                    className={`writing-desk-grid${focusMode ? " is-focus" : ""}`}
                  >
                    <div className="panel editor-panel">
                      <div className="editor-heading">
                        <div>
                          <span className="eyebrow">
                            {entry.name} · PAGE CONTENT
                          </span>
                          <input
                            className="title-input"
                            aria-label="Page title"
                            dir="auto"
                            value={section.title}
                            onChange={(e) =>
                              editSection({ title: e.target.value })
                            }
                          />
                        </div>
                        <div className="page-position">
                          <label>
                            Navigation level
                            <select
                              aria-label="Page navigation level"
                              value={currentOutline?.depth || 1}
                              onChange={(e) =>
                                setPageLevel(Number(e.target.value))
                              }
                            >
                              {writingLevels.map((l, i) => (
                                <option
                                  key={l.id}
                                  value={i + 1}
                                  disabled={
                                    i >
                                    (outline[
                                      outline.findIndex(
                                        (p) => p.page.id === section.id,
                                      ) - 1
                                    ]?.depth || 0)
                                  }
                                >
                                  {l.name}
                                </option>
                              ))}
                            </select>
                          </label>
                          <label>
                            PDF heading
                            <select
                              aria-label="Page heading"
                              value={section.kind}
                              onChange={(e) =>
                                editSection({
                                  kind: e.target.value as Section["kind"],
                                })
                              }
                            >
                              <option value="chapter">Chapter</option>
                              <option value="section">Section</option>
                              <option value="subsection">Subsection</option>
                              <option value="text">Text only</option>
                            </select>
                          </label>
                        </div>
                      </div>
                      {section.format === "structured" ? (
                        <WritingEditor
                          key={`${book.id}:${entry.id}:${section.id}`}
                          ref={writer}
                          generalComponents={
                            template.general_components ??
                            defaultGeneralComponents()
                          }
                          components={template.components || []}
                          onManageComponents={openComponents}
                          value={section.document!}
                          onChange={(document) => editSection({ document })}
                        />
                      ) : (
                        <>
                          <p className="notice">
                            Migrated ConTeXt content inside a standard page.
                          </p>
                          <SourceEditor
                            key={`${book.id}:${entry.id}:${section.id}`}
                            ref={raw}
                            label="Section ConTeXt content"
                            value={section.source || ""}
                            onChange={(source) => editSection({ source })}
                          />
                        </>
                      )}
                      <div className="editor-footer">
                        <span>
                          <code>{sectionFilePath}</code>
                        </span>
                        <span>
                          {wordCount} {wordCount === 1 ? "word" : "words"} · ~
                          {readingMinutes} min read
                        </span>
                      </div>
                    </div>
                    {mode === "writing" &&
                      tab === "pages" &&
                      !focusMode &&
                      renderPreview()}
                  </div>

                  {tab === "references" && (
                    <div className="panel focused-panel">
                      <ReferencesPanel
                        references={book.references || []}
                        onChange={(references) => editBook({ references })}
                        onInsert={insertCitation}
                        canInsert={section.format === "structured"}
                      />
                    </div>
                  )}

                  {tab === "media" && (
                    <div className="panel focused-panel">
                      <MediaPanel
                        assets={folderAssets.filter((a) =>
                          a.media_type.startsWith("image/"),
                        )}
                        template={template}
                        totalCount={assets.length}
                        totalBytes={totalAssetBytes}
                        usedIDs={usedAssetIDs}
                        onUpload={upload}
                        onDelete={deleteAsset}
                        onInsert={insertFigure}
                        onNotify={setToast}
                        onError={setToast}
                      />
                    </div>
                  )}

                  {mode === "assets" && tab === "alp" && (
                    <AlpSyncPanel
                      template={template}
                      bookID={book.id}
                      revision={ws.value?.revision || 0}
                      onUploadToFolder={uploadToFolder}
                      onDeleteAsset={deleteAsset}
                      onAssignFolder={assignAssetFolder}
                      onNotify={setToast}
                      onError={setToast}
                    />
                  )}

                  {mode === "assets" && tab === "fonts" && (
                    <div className="panel stage-form">
                      <FontsPanel
                        fonts={folderAssets.filter((a) =>
                          a.media_type.startsWith("font/"),
                        )}
                        attached={template.assets || []}
                        onUpload={upload}
                        onDelete={deleteAsset}
                        onAttach={(nextAssets) =>
                          editTemplate({ assets: nextAssets })
                        }
                        onCreate={newPersian}
                        onError={setToast}
                      />
                    </div>
                  )}

                  {tab === "details" && (
                    <div className="focused-grid">
                      <div>
                        <div className="panel stage-form">
                          <label>
                            Book title
                            <input
                              aria-label="Book title"
                              value={book.title}
                              dir="auto"
                              onChange={(e) =>
                                editBook({ title: e.target.value })
                              }
                            />
                          </label>
                          <label>
                            Template
                            <select
                              aria-label="Book template"
                              value={template.id}
                              onChange={(e) => bindTemplate(e.target.value)}
                            >
                              {ws.value?.templates.map((t) => (
                                <option key={t.id} value={t.id}>
                                  {t.name}
                                </option>
                              ))}
                            </select>
                          </label>
                        </div>
                        <AuthorPanel
                          value={book.author}
                          onChange={(author) => editBook({ author })}
                        />
                        <CoverPanel
                          cover={entry.cover}
                          fieldDefaults={template.cover_defaults.fields}
                          author={book.author}
                          bookTitle={book.title}
                          assets={assets}
                          onChange={(cover) => editEntry({ cover })}
                        />
                      </div>
                      {mode === "writing" && renderPreview()}
                    </div>
                  )}
                </section>

                {mode === "template" && (
                  <>
                    <div
                      className="template-steps"
                      aria-label="Template workflow"
                    >
                      <div className="sidebar-label workflow-label">
                        TEMPLATE BUILDER
                      </div>
                      <nav aria-label="Template stages">
                        {template.workflow.map((s, i) => (
                          <div className="workflow-row" key={s}>
                            <button
                              className={`nav-item${stage === s ? " active" : ""}`}
                              onClick={() => setStage(s)}
                            >
                              <span>{i + 1}</span>
                              {stages[s].title}
                              <small>{stages[s].description}</small>
                            </button>
                            <StageTags
                              template={template}
                              stage={s}
                              onChange={editTemplate}
                              onSelect={(v) => {
                                setStage(s);
                                setStageSelections((old) => ({
                                  ...old,
                                  [s]: v,
                                }));
                              }}
                            />
                            <div className="step-tools">
                              <button
                                aria-label={`Move ${stages[s].title} up`}
                                disabled={i === 0}
                                onClick={() => moveStage(i, -1)}
                              >
                                ↑
                              </button>
                              <button
                                aria-label={`Move ${stages[s].title} down`}
                                disabled={i === template.workflow.length - 1}
                                onClick={() => moveStage(i, 1)}
                              >
                                ↓
                              </button>
                              <button
                                aria-label={`Hide ${stages[s].title} step`}
                                onClick={() => hideStage(s)}
                              >
                                ×
                              </button>
                            </div>
                          </div>
                        ))}
                      </nav>
                      <label className="add-step-label">
                        Add a template stage
                        <select
                          aria-label="Add template stage"
                          value=""
                          onChange={(e) => {
                            const s = e.target.value as Step;
                            if (s) {
                              editTemplate({
                                workflow: [...template.workflow, s],
                              });
                              setStage(s);
                            }
                          }}
                        >
                          <option value="">Choose a stage…</option>
                          {(Object.keys(stages) as Step[])
                            .filter((s) => !template.workflow.includes(s))
                            .map((s) => (
                              <option key={s} value={s}>
                                {stages[s].title}
                              </option>
                            ))}
                        </select>
                      </label>
                    </div>

                    <div className="template-identity panel">
                      <button
                        className="button secondary"
                        onClick={createBlankTemplate}
                      >
                        Create blank template
                      </button>
                      <button
                        type="button"
                        className="button secondary"
                        onClick={() => setShowGallery(true)}
                      >
                        Starter gallery
                      </button>
                      <label>
                        Template name
                        <input
                          aria-label="Template name"
                          value={template.name}
                          onChange={(e) =>
                            editTemplate({ name: e.target.value })
                          }
                        />
                      </label>
                      <button
                        className="button secondary"
                        onClick={duplicateTemplate}
                      >
                        Duplicate as new template
                      </button>
                      <button
                        className="button secondary"
                        onClick={openComponents}
                      >
                        Manage components
                      </button>
                    </div>

                    <FileVersions
                      key={template.id + stage}
                      onActivate={(category, tag) =>
                        editBook({ tags: { ...book.tags, [category]: tag } })
                      }
                      template={template}
                      stage={stage}
                      selection={fileSelection}
                      book={book}
                      onSelect={(v) =>
                        setStageSelections((old) => ({ ...old, [stage]: v }))
                      }
                      onChange={editTemplate}
                    />

                    <div hidden={!showNative}>
                      {stage === "components" && (
                        <ComponentLibrary
                          template={template}
                          onChange={editTemplate}
                        />
                      )}
                      {template.workflow.includes(stage) &&
                        stage === "languages" && (
                          <LanguagesPanel
                            directionSetups={template.direction_setups}
                            onDirectionSetups={(direction_setups) =>
                              editTemplate({ direction_setups })
                            }
                            languages={template.languages}
                            onChange={(languages) =>
                              editTemplate({ languages })
                            }
                          />
                        )}
                      {template.workflow.includes(stage) &&
                        stage === "layout" && (
                          <OutputsPanel
                            template={template}
                            selected={book.output_id}
                            onSelect={(output_id) => editBook({ output_id })}
                            onChange={(outputs) => editTemplate({ outputs })}
                          />
                        )}
                      {template.workflow.includes(stage) &&
                        stage === "fonts" && (
                          <div className="panel stage-form">
                            <FontsPanel
                              fonts={assets.filter((a) =>
                                a.media_type.startsWith("font/"),
                              )}
                              attached={template.assets || []}
                              onUpload={upload}
                              onDelete={deleteAsset}
                              onAttach={(nextAssets) =>
                                editTemplate({ assets: nextAssets })
                              }
                              onCreate={newPersian}
                              onError={setToast}
                            />
                            <h3>Shared typography</h3>
                            <p className="helper">
                              Language-specific typography is configured in the
                              Languages stage.
                            </p>
                            <SourceEditor
                              label="Shared typography"
                              value={template.setups.typography}
                              onChange={(v) => setSetup("typography", v)}
                            />
                          </div>
                        )}
                      {template.workflow.includes(stage) &&
                        stage === "author" && (
                          <AuthorPanel
                            value={template.author_defaults}
                            onChange={(author_defaults) =>
                              editTemplate({ author_defaults })
                            }
                          />
                        )}
                      {template.workflow.includes(stage) &&
                        stage === "cover" && (
                          <div className="focused-grid">
                            <div>
                              <CoverPanel
                                cover={template.cover_defaults}
                                design
                                author={template.author_defaults}
                                bookTitle="Book title"
                                assets={assets}
                                onChange={(cover_defaults) =>
                                  editTemplate({ cover_defaults })
                                }
                              />
                              <div className="panel stage-form">
                                <h3>Cover design command</h3>
                                <p className="helper">
                                  Design any layout with ConTeXt layers, images
                                  and MetaPost. LabCover receives title,
                                  subtitle, author, date and image; custom
                                  fields are available through labcover
                                  variables. Use proportions of paperwidth,
                                  paperheight and textwidth so the same design
                                  adapts to each output size. A blank source
                                  uses the starter layout.
                                </p>
                                <SourceEditor
                                  label="Cover design source"
                                  value={template.setups.cover}
                                  onChange={(v) => setSetup("cover", v)}
                                />
                              </div>
                            </div>
                            {renderPreview(true)}
                          </div>
                        )}
                      {template.workflow.includes(stage) &&
                        stage === "media" && (
                          <TemplateResources
                            assets={assets}
                            template={template}
                            onAttach={(images) => editTemplate({ images })}
                            onUpload={upload}
                            onError={setToast}
                          />
                        )}
                      {template.workflow.includes(stage) &&
                        stage === "references" && (
                          <div className="panel stage-form">
                            <h2>Reference commands</h2>
                            <p className="helper">
                              Author source records stay in Writing. Standard
                              citations render as footnotes; additional ConTeXt
                              reference definitions belong here.
                            </p>
                            <SourceEditor
                              label="Reference setup"
                              value={template.setups.references}
                              onChange={(v) => setSetup("references", v)}
                            />
                          </div>
                        )}
                      {template.workflow.includes(stage) &&
                        (stage === "symbols" ||
                          stage === "formulas" ||
                          stage === "metapost") && (
                          <ComponentsPanel
                            kind={
                              stage === "symbols"
                                ? "symbol"
                                : stage === "formulas"
                                  ? "formula"
                                  : "metapost"
                            }
                            components={template.components || []}
                            onChange={(components) =>
                              editTemplate({ components })
                            }
                          />
                        )}
                      {!template.workflow.length && (
                        <div className="notice">
                          Add a template stage from the menu to start designing.
                        </div>
                      )}
                      <details className="advanced-setups">
                        <summary>Shared setup files</summary>
                        <div className="panel stage-form">
                          <div className="tabs">
                            {(
                              [
                                "layout",
                                "typography",
                                "components",
                                "cover",
                                "references",
                              ] as const
                            ).map((k) => (
                              <button
                                key={k}
                                className={`tab${setupTab === k ? " active" : ""}`}
                                onClick={() => setSetupTab(k)}
                              >
                                {k}
                              </button>
                            ))}
                          </div>
                          <SourceEditor
                            key={setupTab}
                            label={`${setupTab} setup source`}
                            value={template.setups[setupTab]}
                            onChange={(v) => setSetup(setupTab, v)}
                          />
                        </div>
                      </details>
                    </div>
                  </>
                )}

                {mode === "build" && (
                  <BuildLab
                    book={book}
                    template={template}
                    target={buildTarget}
                    onTarget={setBuildTarget}
                    onEntry={chooseEntry}
                    onOutput={(output_id) => editBook({ output_id })}
                    onBuild={() => void buildPDF()}
                    building={building || ws.saving}
                    result={result}
                    preview={renderPreview(buildTarget === "template-cover")}
                  />
                )}

                {mode === "project" && (
                  <ProjectFiles
                    files={files}
                    loading={filesBusy}
                    onRefresh={() => void refreshFiles()}
                  />
                )}

                {mode === "skills" && (
                  <>
                    <div className="notice">
                      Connect AI assistants safely from your terminal using{" "}
                      <code>context-studio mcp</code> (stdio MCP server) or{" "}
                      <code>context-studio pages/tags/build --json</code>. The
                      scoped instructions below travel with this workspace.
                    </div>
                    {ws.value?.skills.map((s) => (
                      <div className="panel stage-form skill-card" key={s.id}>
                        <label>
                          Skill name
                          <input
                            aria-label="Skill name"
                            value={s.name}
                            onChange={(e) =>
                              editSkill(s.id, { name: e.target.value })
                            }
                          />
                        </label>
                        <label>
                          Scope
                          <input
                            value={s.scope}
                            onChange={(e) =>
                              editSkill(s.id, { scope: e.target.value })
                            }
                          />
                        </label>
                        <label>
                          Instructions
                          <textarea
                            className="code-area"
                            aria-label="Skill instructions"
                            value={s.instructions}
                            dir="auto"
                            onChange={(e) =>
                              editSkill(s.id, { instructions: e.target.value })
                            }
                          />
                        </label>
                      </div>
                    ))}
                    <button
                      className="button secondary"
                      onClick={() =>
                        ws.change((w) => ({
                          ...w,
                          skills: [
                            ...w.skills,
                            {
                              id: uid(),
                              name: "Untitled skill",
                              scope: "General",
                              instructions: "",
                            },
                          ],
                        }))
                      }
                    >
                      + New skill
                    </button>
                  </>
                )}
              </>
            )}
          </div>
        </main>
      </div>

      {ws.conflict && book && (
        <ConflictModal
          conflict={ws.conflict}
          currentBookID={book.id}
          onSaveAsCopy={async (id) => {
            try {
              const newID = await ws.saveConflictBookCopy(id);
              setBookID(newID);
              setToast("Recovered your edits into a new book copy.");
            } catch (e) {
              setToast(errorText(e));
            }
          }}
          onReload={async () => {
            try {
              await ws.reload();
              setToast("Reloaded the latest workspace revision.");
            } catch (e) {
              setToast(errorText(e));
            }
          }}
          onClose={ws.dismissConflict}
        />
      )}

      {showGallery && (
        <TemplateGallery
          onSelectPreset={applyPreset}
          onBlank={createBlankTemplate}
          onClose={() => setShowGallery(false)}
        />
      )}

      {showTeam && session?.required && (
        <TeamDrawer session={session} onClose={() => setShowTeam(false)} />
      )}

      {toast && (
        <div className="toast" role="alert">
          {toast}
        </div>
      )}
    </>
  );
}
