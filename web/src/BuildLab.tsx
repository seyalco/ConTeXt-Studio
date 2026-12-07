import { useEffect, useState, type ReactNode } from "react";
import { currentProject, json, payload } from "./api";
import type { CommandCheck } from "./features/InstallerWindow";
import type { LiveBuildStatus } from "./features/PreviewPane";
import type { Book, BuildResult, Template } from "./types";

export type BuildTarget = "book" | "cover" | "template-cover";
type CompilerStatus = {
  ready: boolean;
  message: string;
  backend?: string;
  mode?: string;
  root?: string;
  context_command?: string;
  configurable?: boolean;
  commands?: CommandCheck[];
};
type Projects = { projects: { id: string; path: string }[] };

export function BuildLab({
  book,
  template,
  target,
  onTarget,
  onEntry,
  onOutput,
  onBuild,
  building,
  result,
  preview,
}: {
  book: Book;
  template: Template;
  target: BuildTarget;
  onTarget: (value: BuildTarget) => void;
  onEntry: (id: string) => void;
  onOutput: (id: string) => void;
  onBuild: () => void;
  building: boolean;
  result?: BuildResult & { message: string };
  preview: ReactNode;
}) {
  const [status, setStatus] = useState<CompilerStatus>();
  const [root, setRoot] = useState("");
  const [outputPath, setOutputPath] = useState("");
  const [busy, setBusy] = useState(false);
  const [installing, setInstalling] = useState(false);
  const [installLive, setInstallLive] = useState<LiveBuildStatus>();
  const [tested, setTested] = useState<BuildResult>();
  const [error, setError] = useState("");

  async function refresh() {
    try {
      const next = await json<CompilerStatus>("/api/compiler");
      setStatus(next);
      setRoot(next.root || "");
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    }
  }

  useEffect(() => {
    void refresh();
    void json<Projects>("/api/projects")
      .then((p) => {
        const path = p.projects.find((v) => v.id === currentProject)?.path;
        setOutputPath(path ? path + "/outputs" : "");
      })
      .catch(() => setOutputPath(""));
  }, []);

  useEffect(() => {
    if (!installing) {
      setInstallLive(undefined);
      return;
    }
    let active = true;
    const timer = setInterval(async () => {
      try {
        const s = await json<LiveBuildStatus>("/api/build/status");
        if (active) setInstallLive(s);
      } catch {
        // ignore transient poll failure
      }
    }, 500);
    return () => {
      active = false;
      clearInterval(timer);
    };
  }, [installing]);

  async function configure() {
    setBusy(true);
    setError("");
    setTested(undefined);
    try {
      const next = await json<CompilerStatus>(
        "/api/compiler",
        payload("PUT", { root }),
      );
      setStatus(next);
      setRoot(next.root || "");
      window.dispatchEvent(new Event("compiler-configured"));
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    } finally {
      setBusy(false);
    }
  }

  async function useTerminalPath() {
    setBusy(true);
    setError("");
    setTested(undefined);
    try {
      const next = await json<CompilerStatus>(
        "/api/compiler",
        payload("PUT", { mode: "path" }),
      );
      setStatus(next);
      setRoot(next.root || "");
      window.dispatchEvent(new Event("compiler-configured"));
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    } finally {
      setBusy(false);
    }
  }

  async function installOfficialLMTX() {
    setInstalling(true);
    setBusy(true);
    setError("");
    setTested(undefined);
    try {
      const targetRoot = status?.ready ? root.trim() : "";
      const next = await json<CompilerStatus>(
        "/api/compiler/install",
        payload("POST", { root: targetRoot }),
      );
      setStatus(next);
      setRoot(next.root || "");
      window.dispatchEvent(new Event("compiler-configured"));
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    } finally {
      setInstalling(false);
      setBusy(false);
    }
  }

  async function test() {
    setBusy(true);
    setError("");
    setTested(undefined);
    try {
      setTested(
        await json<BuildResult>("/api/compiler/test", { method: "POST" }),
      );
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    } finally {
      setBusy(false);
    }
  }

  async function cancelActiveJob() {
    try {
      await json("/api/build/cancel", payload("POST", {}));
    } catch {
      // ignore
    }
  }

  const rootDirty =
    !!status?.configurable && root.trim() !== (status.root || "");
  const chosen =
    template.tag_categories
      ?.map((c) => {
        const tag = c.tags.find((t) => t.id === book.tags?.[c.id]);
        return tag ? `${c.name}: ${tag.name}` : "";
      })
      .filter(Boolean) || [];

  return (
    <div className="build-lab">
      <div className="build-lab-controls">
        <section className="panel stage-form build-setup">
          <div className="build-lab-intro">
            <span className="build-lab-badge">OUTPUTS</span>
            <h2>Build your document</h2>
          </div>
          <p className="helper">
            Select a language, size and target, then build (or press{" "}
            <kbd>Ctrl+Enter</kbd> anywhere). Changes are saved before
            compilation.
          </p>
          <div className="build-fields">
            <label>
              Language entry
              <select
                aria-label="Build language entry"
                value={book.entry_id}
                onChange={(e) => onEntry(e.target.value)}
              >
                {book.entries.map((e) => (
                  <option key={e.id} value={e.id}>
                    {e.name}
                  </option>
                ))}
              </select>
            </label>
            <label>
              Output size
              <select
                aria-label="Build output size"
                value={book.output_id}
                onChange={(e) => onOutput(e.target.value)}
              >
                {template.outputs.map((o) => (
                  <option key={o.id} value={o.id}>
                    {o.name}
                  </option>
                ))}
              </select>
            </label>
            <label>
              What to build
              <select
                aria-label="Build target"
                value={target}
                onChange={(e) => onTarget(e.target.value as BuildTarget)}
              >
                <option value="book">Full book</option>
                <option value="cover">Book cover</option>
                <option value="template-cover">Template cover</option>
              </select>
            </label>
          </div>
          <p className="helper">
            {chosen.length
              ? `Active tags: ${chosen.join(" · ")}`
              : "Custom tags: shared"}
            . Change tags in the sidebar.
          </p>
          <div className="actions">
            <button
              className="button primary"
              disabled={building || busy || rootDirty}
              onClick={onBuild}
            >
              {building ? "Building…" : "Build PDF"}
            </button>
            {building && (
              <button
                type="button"
                className="button secondary"
                onClick={() => void cancelActiveJob()}
              >
                Cancel build
              </button>
            )}
            {result?.pdf_url && (
              <a className="button secondary" href={result.pdf_url} download>
                Download PDF
              </a>
            )}
          </div>
          {outputPath && (
            <p className="helper">
              Successful PDFs are saved in <code>{outputPath}</code>. The latest
              successful result is kept independently for each selection.
            </p>
          )}
        </section>

        <section className="panel stage-form compiler-panel">
          <div className="build-lab-intro">
            <span className="build-lab-badge">ENGINE</span>
            <h2>ConTeXt LMTX compiler</h2>
          </div>
          <p
            className={`compiler-indicator ${status?.ready ? "is-ready" : ""}`}
            role="status"
          >
            <span aria-hidden="true">●</span>{" "}
            {status
              ? status.ready
                ? status.mode === "path"
                  ? "Ready via terminal PATH"
                  : "Prerequisites found"
                : "Setup needed"
              : "Checking…"}
          </p>
          <p className="helper">{status?.message}</p>

          {!!status?.commands?.length && (
            <ul
              className="compiler-cmd-chips"
              aria-label="Required terminal commands"
            >
              {status.commands.map((c) => (
                <li
                  key={c.name}
                  className={`compiler-cmd-chip ${c.found ? "is-found" : ""}`}
                  title={c.path || c.purpose || ""}
                >
                  <code>{c.name}</code>
                  <span>
                    {c.found
                      ? c.path || "available"
                      : c.required
                        ? "missing"
                        : "optional"}
                  </span>
                </li>
              ))}
            </ul>
          )}

          {status?.configurable && !status.ready && (
            <div className="auto-provision-box">
              <strong>Optional one-click standalone setup</strong>
              <p className="helper">
                Prefer installing manually via your terminal (apt, dnf, TeX
                Live, Nix)? Install <code>context</code> however you like and
                click <strong>Use from terminal (PATH)</strong> or{" "}
                <strong>Check again</strong>. Or download standalone ConTeXt
                LMTX automatically:
              </p>
              <div className="actions">
                <button
                  type="button"
                  className="button primary"
                  disabled={busy || building}
                  onClick={() => void installOfficialLMTX()}
                >
                  {installing
                    ? "Downloading & configuring LMTX…"
                    : "Download & set up ConTeXt LMTX"}
                </button>
                {installing && (
                  <button
                    type="button"
                    className="button secondary"
                    onClick={() => void cancelActiveJob()}
                  >
                    Cancel
                  </button>
                )}
              </div>
              {installing && installLive?.log && (
                <pre className="live-install-log">{installLive.log}</pre>
              )}
            </div>
          )}

          {status?.configurable && (
            <>
              <label>
                LMTX installation folder
                <input
                  aria-label="LMTX installation folder"
                  value={root}
                  onChange={(e) => {
                    setRoot(e.target.value);
                    setTested(undefined);
                  }}
                  placeholder="/home/you/context or leave blank for terminal PATH"
                />
              </label>
              <p className="helper">
                Optional: point to any ConTeXt folder or <code>bin</code>{" "}
                directory, or click <strong>Use from terminal (PATH)</strong> to
                use whichever <code>context</code> command is available in your
                terminal.
              </p>
              <div className="actions">
                <button
                  className="button secondary"
                  disabled={busy || building || !root.trim()}
                  onClick={() => void configure()}
                >
                  Save compiler folder
                </button>
                <button
                  type="button"
                  className="button secondary"
                  disabled={busy || building}
                  onClick={() => void useTerminalPath()}
                >
                  Use from terminal (PATH)
                </button>
              </div>
            </>
          )}
          {rootDirty && (
            <p className="helper">Save the folder before testing or building.</p>
          )}
          <div className="actions">
            <button
              className="button secondary"
              disabled={busy || building || !status?.ready || rootDirty}
              onClick={() => void test()}
            >
              {busy && !installing ? "Testing…" : "Test compiler"}
            </button>
            <button
              className="button secondary"
              disabled={busy || building}
              onClick={() => void refresh()}
            >
              Check again
            </button>
          </div>
          <p className="helper">
            A compiler test builds a small PDF inside the isolated sandbox. The
            first build prepares ConTeXt’s format cache.
          </p>
          {error && (
            <p className="notice" role="alert">
              {error}
            </p>
          )}
          {tested && (
            <div
              className={tested.success ? "compiler-test-success" : "notice"}
              role="status"
            >
              <strong>
                {tested.success
                  ? "Compiler test passed"
                  : "Compiler test failed"}
              </strong>
              <details open={!tested.success}>
                <summary>Test log</summary>
                <pre>{tested.log || "No log was returned."}</pre>
              </details>
            </div>
          )}
          {!status?.ready && (
            <details>
              <summary>Manual installation &amp; sandbox notes</summary>
              {status?.backend === "podman" ? (
                <p>
                  Check that Podman can access the image named by
                  CONTEXT_STUDIO_IMAGE. To use a local standalone LMTX
                  installation instead, unset CONTEXT_STUDIO_IMAGE and restart.
                </p>
              ) : (
                <>
                  <p>
                    On Linux, ensure Bubblewrap and util-linux are installed
                    (Fedora: <code>sudo dnf install bubblewrap util-linux</code>
                    ; Ubuntu/Debian:{" "}
                    <code>sudo apt install bubblewrap util-linux</code>), or run{" "}
                    <code>context-studio setup</code> from a terminal.{" "}
                    <a
                      href="https://lmtx.pragma-ade.nl/install-lmtx/installation.pdf"
                      target="_blank"
                      rel="noreferrer"
                    >
                      Official ConTeXt LMTX installation guide
                    </a>
                    .
                  </p>
                </>
              )}
            </details>
          )}
        </section>
      </div>
      <div className="build-lab-preview">{preview}</div>
    </div>
  );
}
