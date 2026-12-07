import { ProjectsPanel } from "../ProjectsPanel";
import { ActiveTags } from "../Tags";
import { siblingIndex, type OutlinePage } from "../writingOutline";
import type { Book, Entry, Section, Template } from "../types";

export type StudioMode =
  | "writing"
  | "template"
  | "project"
  | "skills"
  | "assets"
  | "build";

export function StudioSidebar({
  openOnMobile,
  onCloseMobile,
  beforeSwitch,
  disabled,
  onError,
  books,
  book,
  entry,
  section,
  template,
  outline,
  mode,
  onSelectBook,
  onNewBook,
  onOpenGallery,
  onLanguage,
  onOutput,
  onTags,
  onManageTags,
  onSelectMode,
  onSelectPage,
  onMovePage,
  onAddPage,
  onAddEntry,
  onOpenInstaller,
}: {
  openOnMobile: boolean;
  onCloseMobile: () => void;
  beforeSwitch: () => Promise<unknown>;
  disabled: boolean;
  onError: (message: string) => void;
  books: Book[];
  book?: Book;
  entry?: Entry;
  section?: Section;
  template?: Template;
  outline: OutlinePage[];
  mode: StudioMode;
  onSelectBook: (id: string) => void;
  onNewBook: () => void;
  onOpenGallery: () => void;
  onLanguage: (id: string) => void;
  onOutput: (id: string) => void;
  onTags: (tags: Record<string, string>) => void;
  onManageTags: () => void;
  onSelectMode: (mode: StudioMode) => void;
  onSelectPage: (id: string) => void;
  onMovePage: (index: number, delta: number) => void;
  onAddPage: () => void;
  onAddEntry: (languageID: string) => void;
  onOpenInstaller?: () => void;
}) {
  const realms = [
    ["writing", "Writing", "Pages & language entries", "Sections", "▤"],
    ["template", "Template", "Design & output sizes", "Setups", "◇"],
    ["assets", "Assets", "Images, fonts & sources", "Sources", "▧"],
    ["build", "Build", "Compile, inspect & download", "Outputs", "▣"],
  ] as const;

  return (
    <>
      {openOnMobile && (
        <div
          className="mobile-drawer-scrim"
          aria-hidden="true"
          onClick={onCloseMobile}
        />
      )}
      <aside
        className={`sidebar workflow-sidebar${openOnMobile ? " is-open" : ""}`}
      >
        <ProjectsPanel
          beforeSwitch={beforeSwitch}
          disabled={disabled}
          onError={onError}
        />
        <label className="sidebar-label">CURRENT BOOK</label>
        <select
          aria-label="Current book"
          className="book-picker"
          value={book?.id || ""}
          onChange={(e) => {
            onSelectBook(e.target.value);
            onCloseMobile();
          }}
        >
          {books.map((b) => (
            <option key={b.id} value={b.id}>
              {b.title || "Untitled"}
            </option>
          ))}
        </select>
        <div className="sidebar-book-actions">
          <button
            className="button secondary"
            disabled={!template}
            onClick={() => {
              onNewBook();
              onCloseMobile();
            }}
          >
            + New book
          </button>
          <button
            type="button"
            className="button secondary"
            disabled={!template}
            onClick={() => {
              onOpenGallery();
              onCloseMobile();
            }}
          >
            Presets
          </button>
        </div>

        {template && book && (
          <ActiveTags
            template={template}
            book={book}
            onLanguage={onLanguage}
            onOutput={onOutput}
            onTags={onTags}
            onManage={onManageTags}
          />
        )}

        <nav className="world-nav" aria-label="Workspace">
          {realms.map(([id, title, description, folder, icon]) => (
            <button
              key={id}
              className={mode === id ? "active" : ""}
              aria-current={mode === id ? "page" : undefined}
              onClick={() => {
                onSelectMode(id);
                onCloseMobile();
              }}
            >
              <span className="world-icon" aria-hidden="true">
                {id === "build" ? (
                  <svg
                    viewBox="0 0 24 24"
                    fill="none"
                    stroke="currentColor"
                    strokeWidth="1.7"
                    strokeLinecap="round"
                    strokeLinejoin="round"
                  >
                    <path d="M3 7a2 2 0 0 1 2-2h5l2 2h7a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z" />
                    <path d="M8 13h8m-4-4v8" />
                  </svg>
                ) : (
                  icon
                )}
              </span>
              <span>
                <strong>{title}</strong>
                <small>{description}</small>
              </span>
              <code>{folder}</code>
            </button>
          ))}
        </nav>

        {mode === "template" && template ? (
          <div className="world-note">
            <strong>{template.name}</strong>
            <p>
              Design the shared template above. Every language uses its commands
              and resources.
            </p>
          </div>
        ) : (
          mode === "writing" &&
          book && (
            <>
              <div className="sidebar-label workflow-label">YOUR PAGES</div>
              <nav aria-label="Language pages">
                {book.entries.map((e) => (
                  <div
                    className="entry-group"
                    key={e.id}
                    hidden={e.id !== entry?.id}
                  >
                    {e.id === entry?.id && (
                      <div className="sidebar-label">{e.name} · PAGES</div>
                    )}
                    {e.id === entry?.id &&
                      e.sections.map((s, i) => (
                        <div
                          className="section-row"
                          key={s.id}
                          style={{
                            paddingInlineStart: `${Math.max(0, ((outline[i]?.depth || 1) - 1) * 10)}px`,
                          }}
                        >
                          <button
                            className={`item${section?.id === s.id ? " active" : ""}`}
                            onClick={() => {
                              onSelectPage(s.id);
                              onCloseMobile();
                            }}
                          >
                            <span className="item-icon">
                              {outline[i]?.number || i + 1}
                            </span>
                            <span className="item-text">
                              <strong dir="auto">
                                {s.title || "Untitled page"}
                              </strong>
                            </span>
                          </button>
                          <div className="step-tools">
                            <button
                              aria-label={`Move page ${i + 1} up`}
                              disabled={siblingIndex(outline, i, -1) < 0}
                              onClick={() => onMovePage(i, -1)}
                            >
                              ↑
                            </button>
                            <button
                              aria-label={`Move page ${i + 1} down`}
                              disabled={siblingIndex(outline, i, 1) < 0}
                              onClick={() => onMovePage(i, 1)}
                            >
                              ↓
                            </button>
                          </div>
                        </div>
                      ))}
                  </div>
                ))}
              </nav>
              <button className="button secondary" onClick={onAddPage}>
                + New page
              </button>
              <label className="add-step-label">
                Add language entry
                <select
                  aria-label="Add language entry"
                  value=""
                  onChange={(e) => {
                    if (e.target.value) onAddEntry(e.target.value);
                  }}
                >
                  <option value="">Choose template language…</option>
                  {template?.languages
                    .filter(
                      (l) => !book.entries.some((e) => e.language_id === l.id),
                    )
                    .map((l) => (
                      <option key={l.id} value={l.id}>
                        {l.name}
                      </option>
                    ))}
                </select>
              </label>
            </>
          )
        )}

        <div className="workspace-links">
          <button
            className={mode === "project" ? "active" : ""}
            onClick={() => {
              onSelectMode("project");
              onCloseMobile();
            }}
          >
            Project structure
          </button>
          <button
            className={mode === "skills" ? "active" : ""}
            onClick={() => {
              onSelectMode("skills");
              onCloseMobile();
            }}
          >
            Instructions
          </button>
          {onOpenInstaller && (
            <button
              type="button"
              onClick={() => {
                onOpenInstaller();
                onCloseMobile();
              }}
            >
              Setup &amp; Uninstall
            </button>
          )}
        </div>
      </aside>
    </>
  );
}
