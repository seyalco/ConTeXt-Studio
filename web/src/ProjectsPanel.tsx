import { useEffect, useState } from "react";
import { currentProject, json, payload } from "./api";

type Project = { id: string; name: string; path: string };
type Projects = { root: string; projects: Project[] };

export function ProjectsPanel({
  beforeSwitch,
  disabled,
  onError,
}: {
  beforeSwitch: () => Promise<unknown>;
  disabled: boolean;
  onError: (message: string) => void;
}) {
  const [listing, setListing] = useState<Projects>();
  const [name, setName] = useState("");
  const [creating, setCreating] = useState(false);
  const [busy, setBusy] = useState(false);
  useEffect(() => {
    void json<Projects>("/api/projects")
      .then(setListing)
      .catch((e) => onError(String(e)));
  }, []);
  const active = listing?.projects.find((p) => p.id === currentProject);
  async function open(id: string, create = false) {
    setBusy(true);
    try {
      await beforeSwitch();
      if (create) {
        const project = await json<Project>(
          "/api/projects",
          payload("POST", { name }),
        );
        id = project.id;
      }
      const url = new URL(window.location.href);
      url.searchParams.set("project", id);
      window.location.assign(url.href);
    } catch (e) {
      onError(e instanceof Error ? e.message : String(e));
      setBusy(false);
    }
  }
  return (
    <section className="projects-panel" aria-label="Project storage">
      <label className="sidebar-label" htmlFor="project-picker">
        PROJECT
      </label>
      <select
        className="book-picker"
        id="project-picker"
        aria-label="Current project"
        value={currentProject}
        disabled={disabled || busy || !listing}
        onChange={(e) => void open(e.target.value)}
      >
        {!listing && <option value={currentProject}>Loading…</option>}
        {listing?.projects.map((p) => (
          <option key={p.id} value={p.id}>
            {p.name}
          </option>
        ))}
      </select>
      <button className="button secondary" disabled={disabled || busy || currentProject === "welcome"} onClick={() => void open("welcome")}>Open Welcome example</button>
      <div className="project-location">
        <span>Project folder</span>
        <code data-testid="project-path">{active?.path || "Loading…"}</code>
      </div>
      <details className="project-location">
        <summary>Saved on this computer</summary>
        <span>Projects folder</span>
        <code>{listing?.root}</code>
        <p className="helper">
          Each project keeps its own books, templates, resources and PDFs.
          Change the projects folder at startup with <code>--projects-dir</code>{" "}
          or <code>CONTEXT_STUDIO_PROJECTS</code>.
        </p>
      </details>
      {!creating ? (
        <button
          className="button secondary"
          disabled={disabled || busy}
          onClick={() => setCreating(true)}
        >
          New project
        </button>
      ) : (
        <form
          onSubmit={(e) => {
            e.preventDefault();
            void open("", true);
          }}
        >
          <p className="helper">Start with the illustrated Welcome book, reusable components, A5/A4 outputs and a working tag example. Existing projects stay separate.</p>
          <label>
            Project name
            <input
              aria-label="New project name"
              value={name}
              maxLength={200}
              required
              onChange={(e) => setName(e.target.value)}
            />
          </label>
          <div className="actions">
            <button
              className="button secondary"
              disabled={disabled || busy || !name.trim()}
            >
              {busy ? "Creating…" : "Create project"}
            </button>
            <button
              type="button"
              className="button secondary"
              disabled={busy}
              onClick={() => setCreating(false)}
            >
              Cancel
            </button>
          </div>
        </form>
      )}
    </section>
  );
}

