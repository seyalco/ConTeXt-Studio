import { useEffect, useState } from "react";
import { json, payload } from "../api";
import type { LiveBuildStatus } from "./PreviewPane";

export type CommandCheck = {
  name: string;
  required: boolean;
  found: boolean;
  path?: string;
  source?: string;
  purpose?: string;
};

type InstallStatus = {
  platform: string;
  arch: string;
  executable_path: string;
  user_bin_path: string;
  user_bin_installed: boolean;
  system_managed: boolean;
  desktop_entry_path: string;
  desktop_installed: boolean;
  user_desktop_installed: boolean;
  icons_installed: boolean;
  managed_lmtx_dir: string;
  managed_lmtx_installed: boolean;
  managed_lmtx_bytes: number;
  lmtx_download_url: string;
  planned_files: string[];
  projects_dir: string;
  projects_exist: boolean;
  has_bwrap: boolean;
  has_prlimit: boolean;
  has_context_on_path: boolean;
  context_path?: string;
  terminal_commands?: CommandCheck[];
};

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

type Receipt = {
  installed?: string[];
  removed?: string[];
  notes?: string[];
};

type StatusPayload = {
  install: InstallStatus;
  compiler: CompilerStatus;
  can_quit: boolean;
};

type WizardMode = "install" | "uninstall";
type InstallStep = 1 | 2 | 3 | 4 | 5;
type UninstallStep = 1 | 2 | 3;
type EngineChoice = "path" | "folder" | "download";

function formatBytes(bytes: number): string {
  if (!bytes) return "0 B";
  if (bytes < 1024 * 1024) return `${Math.ceil(bytes / 1024)} KiB`;
  return `${(bytes / (1024 * 1024)).toFixed(1)} MiB`;
}

export function InstallerWindow({
  initialMode = "install",
  onOpenStudio,
}: {
  initialMode?: WizardMode;
  onOpenStudio: () => void;
}) {
  const [mode, setMode] = useState<WizardMode>(initialMode);
  const [step, setStep] = useState<InstallStep>(1);
  const [uninstallStep, setUninstallStep] = useState<UninstallStep>(1);

  const [data, setData] = useState<StatusPayload>();
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const [initialized, setInitialized] = useState(false);

  // Install options (user sees exact targets before anything runs; never forces download)
  const [optDesktop, setOptDesktop] = useState(true);
  const [engineChoice, setEngineChoice] = useState<EngineChoice>("path");
  const [existingFolder, setExistingFolder] = useState("");
  const [lmtxTargetDir, setLmtxTargetDir] = useState("");
  const [progressSteps, setProgressSteps] = useState<
    {
      id: string;
      label: string;
      state: "pending" | "running" | "done" | "error";
      detail?: string;
    }[]
  >([]);
  const [liveLog, setLiveLog] = useState("");
  const [installReceipt, setInstallReceipt] = useState<Receipt>();

  // Uninstall options (projects unchecked by default for safety)
  const [rmBinary, setRmBinary] = useState(true);
  const [rmDesktop, setRmDesktop] = useState(true);
  const [rmLMTX, setRmLMTX] = useState(false);
  const [rmProjects, setRmProjects] = useState(false);
  const [confirmProjects, setConfirmProjects] = useState(false);
  const [uninstallReceipt, setUninstallReceipt] = useState<Receipt>();

  async function refresh() {
    try {
      const next = await json<StatusPayload>("/api/install/status");
      setData(next);
      setLmtxTargetDir((prev) => prev || next.install.managed_lmtx_dir);
      if (!initialized) {
        setInitialized(true);
        if (next.install.system_managed) {
          setOptDesktop(false);
        }
        if (next.compiler.mode === "folder" && next.compiler.ready && next.compiler.root) {
          setEngineChoice("folder");
          setExistingFolder(next.compiler.root);
        } else {
          // Default to terminal PATH / manual discovery — never force automatic downloads.
          setEngineChoice("path");
          if (next.compiler.root) {
            setExistingFolder(next.compiler.root);
          }
        }
      }
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    }
  }

  useEffect(() => {
    void refresh();
  }, []);

  useEffect(() => {
    if (!busy || mode !== "install" || step !== 4) return;
    let active = true;
    const timer = setInterval(async () => {
      try {
        const live = await json<LiveBuildStatus>("/api/build/status");
        if (active && live.log) setLiveLog(live.log);
      } catch {
        // ignore transient poll errors
      }
    }, 500);
    return () => {
      active = false;
      clearInterval(timer);
    };
  }, [busy, mode, step]);

  async function runInstallation() {
    if (!data) return;
    setError("");
    setLiveLog("");
    setBusy(true);
    setStep(4);

    const plan: {
      id: string;
      label: string;
      state: "pending" | "running" | "done" | "error";
      detail?: string;
    }[] = [];
    if (optDesktop) {
      plan.push({
        id: "desktop",
        label: "Install executable, desktop launcher & icons",
        state: "pending",
      });
    }
    if (engineChoice === "path") {
      plan.push({
        id: "engine",
        label: "Use ConTeXt command from terminal PATH (no downloads)",
        state: "pending",
      });
    } else if (engineChoice === "folder") {
      plan.push({
        id: "engine",
        label: "Configure existing local ConTeXt folder",
        state: "pending",
      });
    } else {
      plan.push({
        id: "engine",
        label: "Download & configure standalone ConTeXt LMTX (GPLv3)",
        state: "pending",
      });
    }
    plan.push({
      id: "verify",
      label: "Verify Showcase workspace & terminal commands",
      state: "pending",
    });
    setProgressSteps(plan);

    const updateStep = (
      id: string,
      state: "running" | "done" | "error",
      detail?: string,
    ) => {
      setProgressSteps((old) =>
        old.map((s) => (s.id === id ? { ...s, state, detail } : s)),
      );
    };

    const combinedReceipt: Receipt = { installed: [], notes: [] };
    try {
      if (optDesktop) {
        updateStep(
          "desktop",
          "running",
          "Copying binary & writing freedesktop launcher…",
        );
        const res = await json<{
          receipt: Receipt;
          install: InstallStatus;
          compiler: CompilerStatus;
        }>("/api/install/desktop", payload("POST", {}));
        combinedReceipt.installed?.push(...(res.receipt.installed || []));
        setData((old) =>
          old
            ? { ...old, install: res.install, compiler: res.compiler }
            : old,
        );
        updateStep(
          "desktop",
          "done",
          `${res.receipt.installed?.length || 0} files installed`,
        );
      }

      if (engineChoice === "path") {
        updateStep("engine", "running", "Checking terminal PATH for context…");
        const comp = await json<CompilerStatus>(
          "/api/compiler",
          payload("PUT", { mode: "path" }),
        );
        setData((old) => (old ? { ...old, compiler: comp } : old));
        window.dispatchEvent(new Event("compiler-configured"));
        updateStep(
          "engine",
          "done",
          comp.context_command
            ? `Found ${comp.context_command}`
            : "Set to terminal PATH mode (install `context` anytime)",
        );
      } else if (engineChoice === "folder") {
        updateStep(
          "engine",
          "running",
          `Checking ${existingFolder.trim()}…`,
        );
        const comp = await json<CompilerStatus>(
          "/api/compiler",
          payload("PUT", { root: existingFolder.trim() }),
        );
        setData((old) => (old ? { ...old, compiler: comp } : old));
        window.dispatchEvent(new Event("compiler-configured"));
        updateStep(
          "engine",
          "done",
          comp.context_command || comp.root || "Configured",
        );
      } else {
        updateStep(
          "engine",
          "running",
          `Downloading from ${data.install.lmtx_download_url}…`,
        );
        const comp = await json<CompilerStatus>(
          "/api/compiler/install",
          payload("POST", { root: lmtxTargetDir.trim() }),
        );
        combinedReceipt.installed?.push(comp.root || lmtxTargetDir.trim());
        setData((old) => (old ? { ...old, compiler: comp } : old));
        window.dispatchEvent(new Event("compiler-configured"));
        updateStep("engine", "done", comp.root || "Configured");
      }

      updateStep(
        "verify",
        "running",
        "Inspecting environment & Showcase project…",
      );
      const finalStatus = await json<StatusPayload>("/api/install/status");
      setData(finalStatus);
      updateStep(
        "verify",
        "done",
        finalStatus.compiler.ready
          ? "Sandbox & ConTeXt command verified"
          : "Showcase workspace ready (install missing terminal commands anytime)",
      );
      setInstallReceipt(combinedReceipt);
      setStep(5);
    } catch (e) {
      const msg = e instanceof Error ? e.message : String(e);
      setError(msg);
      setProgressSteps((old) =>
        old.map((s) =>
          s.state === "running" ? { ...s, state: "error", detail: msg } : s,
        ),
      );
    } finally {
      setBusy(false);
    }
  }

  async function runUninstall() {
    setBusy(true);
    setError("");
    try {
      const res = await json<{ receipt: Receipt; install: InstallStatus }>(
        "/api/install/uninstall",
        payload("POST", {
          remove_binary: rmBinary,
          remove_desktop: rmDesktop,
          remove_managed_lmtx: rmLMTX,
          remove_projects: rmProjects,
        }),
      );
      setUninstallReceipt(res.receipt);
      setData((old) => (old ? { ...old, install: res.install } : old));
      setUninstallStep(3);
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    } finally {
      setBusy(false);
    }
  }

  async function closeInstaller() {
    try {
      await json("/api/install/quit", payload("POST", {}));
    } catch {
      // ignore if already stopped
    }
    window.close();
  }

  const inst = data?.install;
  const comp = data?.compiler;
  const terminalCmds = inst?.terminal_commands || comp?.commands || [];

  const installStepsMeta: [InstallStep, string][] = [
    [1, "1. Welcome & System Check"],
    [2, "2. Choose Components & Paths"],
    [3, "3. Review Exact Plan"],
    [4, "4. Applying Setup"],
    [5, "5. Complete"],
  ];

  const uninstallStepsMeta: [UninstallStep, string][] = [
    [1, "1. Select Components"],
    [2, "2. Review Exact Paths"],
    [3, "3. Removed"],
  ];

  return (
    <div className="installer-shell">
      <div className="installer-window panel">
        <aside className="installer-rail">
          <div className="installer-brand">
            <img src="/logo.png" alt="" width="36" height="36" />
            <div>
              <strong>ConTeXt Studio</strong>
              <small>Setup &amp; Maintenance</small>
            </div>
          </div>

          <div
            className="installer-mode-tabs"
            role="tablist"
            aria-label="Installer mode"
          >
            <button
              type="button"
              role="tab"
              aria-selected={mode === "install"}
              className={mode === "install" ? "active" : ""}
              disabled={busy}
              onClick={() => {
                setMode("install");
                setError("");
              }}
            >
              Install &amp; Setup
            </button>
            <button
              type="button"
              role="tab"
              aria-selected={mode === "uninstall"}
              className={mode === "uninstall" ? "active" : ""}
              disabled={busy}
              onClick={() => {
                setMode("uninstall");
                setUninstallStep(1);
                setError("");
              }}
            >
              Uninstall
            </button>
          </div>

          <ol className="installer-step-list" aria-label="Wizard steps">
            {mode === "install"
              ? installStepsMeta.map(([num, label]) => (
                  <li
                    key={num}
                    className={
                      step === num
                        ? "is-current"
                        : step > num
                          ? "is-done"
                          : ""
                    }
                  >
                    <span className="step-dot" aria-hidden="true">
                      {step > num ? "✓" : num}
                    </span>
                    <span>{label}</span>
                  </li>
                ))
              : uninstallStepsMeta.map(([num, label]) => (
                  <li
                    key={num}
                    className={
                      uninstallStep === num
                        ? "is-current"
                        : uninstallStep > num
                          ? "is-done"
                          : ""
                    }
                  >
                    <span className="step-dot" aria-hidden="true">
                      {uninstallStep > num ? "✓" : num}
                    </span>
                    <span>{label}</span>
                  </li>
                ))}
          </ol>

          <div className="installer-rail-footer">
            <button
              type="button"
              className="button secondary compact"
              disabled={busy}
              onClick={onOpenStudio}
            >
              Back to Studio
            </button>
          </div>
        </aside>

        <section className="installer-body">
          {error && (
            <div className="notice installer-error" role="alert">
              {error}
            </div>
          )}

          {!data ? (
            <div className="installer-stage">
              <p className="helper">Inspecting your system…</p>
            </div>
          ) : mode === "install" ? (
            <>
              {step === 1 && (
                <div className="installer-stage">
                  <span className="eyebrow">
                    TRANSPARENT STEP-BY-STEP INSTALLER
                  </span>
                  <h1>Welcome to ConTeXt Studio</h1>
                  <p className="helper">
                    Install prerequisites however you prefer — via your OS
                    package manager, TeX Live, Nix, or standalone LMTX — and
                    simply verify command availability below. Automatic
                    downloading is always optional.
                  </p>

                  <div className="installer-check-grid">
                    <div className="check-card">
                      <strong>Platform &amp; Binary</strong>
                      <span className="studio-pill ready">
                        {inst?.platform} / {inst?.arch}
                      </span>
                      <code>{inst?.executable_path}</code>
                    </div>
                    <div className="check-card">
                      <strong>Desktop Integration</strong>
                      <span
                        className={`studio-pill ${inst?.desktop_installed ? "ready" : "subtle"}`}
                      >
                        {inst?.system_managed
                          ? "OS Package (/usr)"
                          : inst?.desktop_installed
                            ? "Installed"
                            : "Not installed yet"}
                      </span>
                      <code>{inst?.desktop_entry_path}</code>
                    </div>
                  </div>

                  <div
                    className="terminal-cmd-panel"
                    aria-label="Terminal command availability"
                  >
                    <div className="terminal-cmd-header">
                      <div>
                        <strong>Terminal Command Availability (`PATH`)</strong>
                        <p className="helper">
                          If you install prerequisites manually, ConTeXt Studio
                          only checks that these commands are reachable from
                          your terminal.
                        </p>
                      </div>
                      <button
                        type="button"
                        className="button secondary compact"
                        onClick={() => void refresh()}
                      >
                        Re-check commands
                      </button>
                    </div>
                    <ul className="terminal-cmd-list">
                      {terminalCmds.map((cmd) => (
                        <li key={cmd.name} className="terminal-cmd-row">
                          <div>
                            <code>{cmd.name}</code>
                            <small>{cmd.purpose}</small>
                          </div>
                          <div className="terminal-cmd-right">
                            {cmd.found && cmd.path ? (
                              <code className="terminal-cmd-path">
                                {cmd.path}
                              </code>
                            ) : (
                              <small>Not found in PATH</small>
                            )}
                            <span
                              className={`studio-pill ${cmd.found ? "ready" : "subtle"}`}
                            >
                              {cmd.found
                                ? "Available"
                                : cmd.required
                                  ? "Missing"
                                  : "Optional"}
                            </span>
                          </div>
                        </li>
                      ))}
                    </ul>
                  </div>

                  <div className="installer-actions">
                    <button
                      type="button"
                      className="button secondary"
                      onClick={() => void refresh()}
                    >
                      Re-check system
                    </button>
                    <button
                      type="button"
                      className="button primary"
                      onClick={() => setStep(2)}
                    >
                      Continue: Choose Components →
                    </button>
                  </div>
                </div>
              )}

              {step === 2 && (
                <div className="installer-stage">
                  <span className="eyebrow">
                    STEP 2 OF 5 · COMPONENTS &amp; PATHS
                  </span>
                  <h1>Choose what to install &amp; where</h1>
                  <p className="helper">
                    You stay in full control: use any <code>context</code>{" "}
                    command already in your terminal, point to an existing
                    folder, or optionally let ConTeXt Studio download standalone
                    LMTX for you.
                  </p>

                  <div className="installer-options">
                    <label className="installer-option-card">
                      <input
                        type="checkbox"
                        checked={optDesktop}
                        disabled={inst?.system_managed}
                        onChange={(e) => setOptDesktop(e.target.checked)}
                      />
                      <div>
                        <strong>
                          Install ConTeXt Studio &amp; Desktop Menu Launcher
                        </strong>
                        <p className="helper">
                          Places the executable at{" "}
                          <code>{inst?.user_bin_path}</code> and adds{" "}
                          <strong>ConTeXt Studio</strong> (with right-click{" "}
                          <em>Setup</em> and <em>Uninstall</em> actions) to your
                          Applications menu.
                          {inst?.system_managed
                            ? " (Already managed by your OS package manager in /usr/bin.)"
                            : ""}
                        </p>
                      </div>
                    </label>

                    <div
                      className="installer-engine-group"
                      role="radiogroup"
                      aria-label="How to provide the ConTeXt engine"
                    >
                      <strong className="engine-group-title">
                        ConTeXt Engine (<code>context</code> command)
                      </strong>

                      <label
                        className={`installer-option-card ${engineChoice === "path" ? "is-selected" : ""}`}
                      >
                        <input
                          type="radio"
                          name="engine-choice"
                          checked={engineChoice === "path"}
                          onChange={() => setEngineChoice("path")}
                        />
                        <div>
                          <strong>
                            Use from terminal (<code>PATH</code>) / Install
                            manually
                          </strong>
                          <p className="helper">
                            {inst?.has_context_on_path
                              ? `Detected in your terminal at ${inst.context_path}. No extra download needed.`
                              : "Install ConTeXt yourself using your OS package manager, TeX Live, Nix, or official LMTX, then click Check commands to verify."}
                          </p>
                          {engineChoice === "path" && (
                            <details className="manual-hints">
                              <summary>
                                Manual terminal install examples (Fedora,
                                Ubuntu/Debian, Arch, official LMTX)
                              </summary>
                              <ul>
                                <li>
                                  <strong>Fedora / RHEL:</strong>{" "}
                                  <code>
                                    sudo dnf install bubblewrap util-linux
                                    texlive-context
                                  </code>
                                </li>
                                <li>
                                  <strong>Ubuntu / Debian:</strong>{" "}
                                  <code>
                                    sudo apt install bubblewrap util-linux
                                    context
                                  </code>
                                </li>
                                <li>
                                  <strong>Arch Linux:</strong>{" "}
                                  <code>
                                    sudo pacman -S bubblewrap util-linux
                                    texlive-context
                                  </code>
                                </li>
                                <li>
                                  <strong>Standalone ConTeXt LMTX:</strong>{" "}
                                  Install from Pragma ADE and add{" "}
                                  <code>tex/texmf-linux-64/bin</code> to your{" "}
                                  <code>PATH</code>.
                                </li>
                              </ul>
                            </details>
                          )}
                        </div>
                      </label>

                      <label
                        className={`installer-option-card ${engineChoice === "folder" ? "is-selected" : ""}`}
                      >
                        <input
                          type="radio"
                          name="engine-choice"
                          checked={engineChoice === "folder"}
                          onChange={() => setEngineChoice("folder")}
                        />
                        <div>
                          <strong>
                            Point to an existing local ConTeXt folder or{" "}
                            <code>bin</code> directory
                          </strong>
                          <p className="helper">
                            Select any standalone LMTX folder or directory
                            containing an executable <code>context</code>{" "}
                            binary without modifying your shell <code>PATH</code>
                            .
                          </p>
                          {engineChoice === "folder" && (
                            <div className="installer-subinput">
                              <span>Existing ConTeXt folder or bin path:</span>
                              <input
                                aria-label="Existing ConTeXt folder"
                                value={existingFolder}
                                placeholder="/home/you/context or /usr/local/texlive/2025/bin/x86_64-linux"
                                onChange={(e) =>
                                  setExistingFolder(e.target.value)
                                }
                              />
                            </div>
                          )}
                        </div>
                      </label>

                      <label
                        className={`installer-option-card ${engineChoice === "download" ? "is-selected" : ""}`}
                      >
                        <input
                          type="radio"
                          name="engine-choice"
                          checked={engineChoice === "download"}
                          onChange={() => setEngineChoice("download")}
                        />
                        <div>
                          <strong>
                            Download &amp; set up official standalone ConTeXt
                            LMTX automatically (optional)
                          </strong>
                          <p className="helper">
                            Downloads the official Pragma ADE bootstrap from{" "}
                            <code>{inst?.lmtx_download_url}</code> (GPLv3
                            external runtime) into a dedicated user folder.
                          </p>
                          {engineChoice === "download" && (
                            <div className="installer-subinput">
                              <span>Target LMTX directory:</span>
                              <input
                                aria-label="Target LMTX directory"
                                value={lmtxTargetDir}
                                onChange={(e) =>
                                  setLmtxTargetDir(e.target.value)
                                }
                              />
                            </div>
                          )}
                        </div>
                      </label>
                    </div>

                    <div className="installer-info-card">
                      <strong>
                        Projects &amp; Default Showcase Workspace
                      </strong>
                      <p className="helper">
                        Your independent projects and the pre-compiled{" "}
                        <strong>Editorial Field Guide</strong> showcase live at:{" "}
                        <code>{inst?.projects_dir}</code>
                      </p>
                    </div>
                  </div>

                  <div className="installer-actions">
                    <button
                      type="button"
                      className="button secondary"
                      onClick={() => setStep(1)}
                    >
                      ← Back
                    </button>
                    <button
                      type="button"
                      className="button primary"
                      disabled={
                        engineChoice === "folder" && !existingFolder.trim()
                      }
                      onClick={() => setStep(3)}
                    >
                      Continue: Review Exact Plan →
                    </button>
                  </div>
                </div>
              )}

              {step === 3 && (
                <div className="installer-stage">
                  <span className="eyebrow">
                    STEP 3 OF 5 · FULL TRANSPARENCY REVIEW
                  </span>
                  <h1>Review exact files &amp; downloads</h1>
                  <p className="helper">
                    Nothing has been written yet. Review the exact actions that
                    will execute when you click <strong>Apply Setup</strong>:
                  </p>

                  <div className="installer-manifest">
                    {optDesktop && (
                      <div className="manifest-block">
                        <strong>
                          1. Local Application Files (Apache-2.0, copied from
                          this binary)
                        </strong>
                        <ul>
                          {inst?.planned_files.map((f) => (
                            <li key={f}>
                              <code>{f}</code>
                            </li>
                          ))}
                        </ul>
                      </div>
                    )}

                    {engineChoice === "path" && (
                      <div className="manifest-block">
                        <strong>
                          ConTeXt Engine: Terminal PATH discovery (zero
                          downloads)
                        </strong>
                        <ul>
                          <li>
                            Mode: <code>path</code> (uses whatever{" "}
                            <code>context</code> command is available in your
                            terminal)
                          </li>
                          <li>
                            Current status:{" "}
                            <code>
                              {inst?.has_context_on_path
                                ? inst.context_path
                                : "Not on PATH yet — install manually anytime"}
                            </code>
                          </li>
                        </ul>
                      </div>
                    )}

                    {engineChoice === "folder" && (
                      <div className="manifest-block">
                        <strong>
                          ConTeXt Engine: Existing local folder (zero downloads)
                        </strong>
                        <ul>
                          <li>
                            Folder: <code>{existingFolder}</code>
                          </li>
                        </ul>
                      </div>
                    )}

                    {engineChoice === "download" && (
                      <div className="manifest-block">
                        <strong>
                          External Compiler Download (ConTeXt LMTX · GPLv3,
                          Pragma ADE)
                        </strong>
                        <ul>
                          <li>
                            Source URL: <code>{inst?.lmtx_download_url}</code>
                          </li>
                          <li>
                            Install folder: <code>{lmtxTargetDir}</code>
                          </li>
                        </ul>
                      </div>
                    )}
                  </div>

                  <div className="installer-actions">
                    <button
                      type="button"
                      className="button secondary"
                      onClick={() => setStep(2)}
                    >
                      ← Back
                    </button>
                    <button
                      type="button"
                      className="button primary"
                      onClick={() => void runInstallation()}
                    >
                      Apply Setup →
                    </button>
                  </div>
                </div>
              )}

              {step === 4 && (
                <div className="installer-stage">
                  <span className="eyebrow">STEP 4 OF 5 · APPLYING SETUP</span>
                  <h1>Setting up ConTeXt Studio…</h1>
                  <ul className="installer-progress-list">
                    {progressSteps.map((s) => (
                      <li key={s.id} className={`state-${s.state}`}>
                        <strong>
                          {s.state === "done"
                            ? "✓"
                            : s.state === "running"
                              ? "◌"
                              : s.state === "error"
                                ? "✕"
                                : "·"}{" "}
                          {s.label}
                        </strong>
                        {s.detail && <small>{s.detail}</small>}
                      </li>
                    ))}
                  </ul>

                  {liveLog && (
                    <details open>
                      <summary>Live installation transcript</summary>
                      <pre>{liveLog}</pre>
                    </details>
                  )}

                  <div className="installer-actions">
                    {busy ? (
                      <button
                        type="button"
                        className="button secondary"
                        onClick={() =>
                          void json("/api/build/cancel", payload("POST", {}))
                        }
                      >
                        Cancel installation
                      </button>
                    ) : (
                      <button
                        type="button"
                        className="button secondary"
                        onClick={() => setStep(3)}
                      >
                        ← Back to Review
                      </button>
                    )}
                  </div>
                </div>
              )}

              {step === 5 && (
                <div className="installer-stage">
                  <span className="eyebrow">STEP 5 OF 5 · READY</span>
                  <h1>ConTeXt Studio is ready!</h1>
                  <p className="helper">
                    Everything is verified. Launch the Studio to open the
                    pre-compiled <strong>Editorial Field Guide</strong> showcase
                    immediately. You can return to this window anytime to
                    re-check terminal commands or uninstall cleanly.
                  </p>

                  {!!installReceipt?.installed?.length && (
                    <details open className="installer-manifest">
                      <summary>
                        Installation receipt ({installReceipt.installed.length}{" "}
                        paths written)
                      </summary>
                      <ul>
                        {installReceipt.installed.map((p) => (
                          <li key={p}>
                            <code>{p}</code>
                          </li>
                        ))}
                      </ul>
                    </details>
                  )}

                  <div className="installer-actions">
                    <button
                      type="button"
                      className="button primary"
                      onClick={onOpenStudio}
                    >
                      Launch ConTeXt Studio →
                    </button>
                  </div>
                </div>
              )}
            </>
          ) : (
            /* --- COMPLETE UNINSTALL MODE --- */
            <>
              {uninstallStep === 1 && (
                <div className="installer-stage">
                  <span className="eyebrow">COMPLETE UNINSTALLER</span>
                  <h1>Uninstall ConTeXt Studio</h1>
                  <p className="helper">
                    Choose exactly which components to remove from your
                    computer. Your writing projects are{" "}
                    <strong>kept safe by default</strong> unless you
                    explicitly check them below.
                  </p>

                  <div className="installer-options">
                    <label className="installer-option-card">
                      <input
                        type="checkbox"
                        checked={rmBinary}
                        onChange={(e) => setRmBinary(e.target.checked)}
                      />
                      <div>
                        <strong>Remove local application binary</strong>
                        <p className="helper">
                          <code>{inst?.user_bin_path}</code>{" "}
                          {inst?.user_bin_installed
                            ? "(installed)"
                            : inst?.system_managed
                              ? "(managed by OS package manager — instructions will be shown)"
                              : "(not present)"}
                        </p>
                      </div>
                    </label>

                    <label className="installer-option-card">
                      <input
                        type="checkbox"
                        checked={rmDesktop}
                        onChange={(e) => setRmDesktop(e.target.checked)}
                      />
                      <div>
                        <strong>
                          Remove Applications menu entry &amp; all icons
                        </strong>
                        <p className="helper">
                          Removes <code>context-studio.desktop</code> and all
                          hicolor PNG/SVG icons from{" "}
                          <code>~/.local/share</code>.
                        </p>
                      </div>
                    </label>

                    <label className="installer-option-card">
                      <input
                        type="checkbox"
                        checked={rmLMTX}
                        disabled={!inst?.managed_lmtx_installed}
                        onChange={(e) => setRmLMTX(e.target.checked)}
                      />
                      <div>
                        <strong>
                          Remove managed ConTeXt LMTX engine{" "}
                          {inst?.managed_lmtx_installed
                            ? `(${formatBytes(inst.managed_lmtx_bytes)})`
                            : "(not installed)"}
                        </strong>
                        <p className="helper">
                          Only removes <code>{inst?.managed_lmtx_dir}</code>.
                          Any separate TeX/ConTeXt installation you manage
                          yourself is never touched.
                        </p>
                      </div>
                    </label>

                    <label className="installer-option-card danger-card">
                      <input
                        type="checkbox"
                        checked={rmProjects}
                        onChange={(e) => {
                          setRmProjects(e.target.checked);
                          if (!e.target.checked) setConfirmProjects(false);
                        }}
                      />
                      <div>
                        <strong>
                          Delete all user projects, templates, assets &amp; PDFs
                        </strong>
                        <p className="helper">
                          Permanently deletes <code>{inst?.projects_dir}</code>.
                          Leave unchecked to keep your books intact.
                        </p>
                      </div>
                    </label>
                  </div>

                  <div className="installer-actions">
                    <button
                      type="button"
                      className="button secondary"
                      onClick={onOpenStudio}
                    >
                      Cancel
                    </button>
                    <button
                      type="button"
                      className="button primary"
                      disabled={
                        !rmBinary && !rmDesktop && !rmLMTX && !rmProjects
                      }
                      onClick={() => setUninstallStep(2)}
                    >
                      Review Paths to Remove →
                    </button>
                  </div>
                </div>
              )}

              {uninstallStep === 2 && (
                <div className="installer-stage">
                  <span className="eyebrow">CONFIRM REMOVAL</span>
                  <h1>Review exact items to be removed</h1>
                  <div className="installer-manifest">
                    <ul>
                      {rmBinary && (
                        <li>
                          Binary: <code>{inst?.user_bin_path}</code>
                        </li>
                      )}
                      {rmDesktop && (
                        <li>
                          Launcher &amp; 7 icons under{" "}
                          <code>~/.local/share/applications</code> and{" "}
                          <code>~/.local/share/icons/hicolor</code>
                        </li>
                      )}
                      {rmLMTX && (
                        <li>
                          Managed LMTX engine:{" "}
                          <code>{inst?.managed_lmtx_dir}</code>
                        </li>
                      )}
                      {rmProjects && (
                        <li>
                          <strong>ALL PROJECTS &amp; PDFs:</strong>{" "}
                          <code>{inst?.projects_dir}</code>
                        </li>
                      )}
                    </ul>
                  </div>

                  {rmProjects && (
                    <label className="checkbox-label installer-confirm-danger">
                      <input
                        type="checkbox"
                        checked={confirmProjects}
                        onChange={(e) => setConfirmProjects(e.target.checked)}
                      />
                      I understand that deleting{" "}
                      <code>{inst?.projects_dir}</code> cannot be undone.
                    </label>
                  )}

                  <div className="installer-actions">
                    <button
                      type="button"
                      className="button secondary"
                      disabled={busy}
                      onClick={() => setUninstallStep(1)}
                    >
                      ← Back
                    </button>
                    <button
                      type="button"
                      className="button secondary danger-outline"
                      disabled={busy || (rmProjects && !confirmProjects)}
                      onClick={() => void runUninstall()}
                    >
                      {busy
                        ? "Removing selected files…"
                        : "Uninstall Selected Components"}
                    </button>
                  </div>
                </div>
              )}

              {uninstallStep === 3 && (
                <div className="installer-stage">
                  <span className="eyebrow">UNINSTALL COMPLETE</span>
                  <h1>ConTeXt Studio components removed</h1>
                  <p className="helper">
                    {uninstallReceipt?.removed?.length
                      ? `Cleanly removed ${uninstallReceipt.removed.length} file(s)/folder(s):`
                      : "No matching user-space files were present to remove."}
                  </p>

                  {!!uninstallReceipt?.removed?.length && (
                    <div className="installer-manifest">
                      <ul>
                        {uninstallReceipt.removed.map((p) => (
                          <li key={p}>
                            <code>{p}</code>
                          </li>
                        ))}
                      </ul>
                    </div>
                  )}

                  {!!uninstallReceipt?.notes?.length && (
                    <div className="notice">
                      {uninstallReceipt.notes.map((n, i) => (
                        <p key={i}>{n}</p>
                      ))}
                    </div>
                  )}

                  <div className="installer-actions">
                    {data.can_quit ? (
                      <button
                        type="button"
                        className="button primary"
                        onClick={() => void closeInstaller()}
                      >
                        Close Installer
                      </button>
                    ) : (
                      <button
                        type="button"
                        className="button secondary"
                        onClick={() => {
                          setMode("install");
                          setStep(1);
                          void refresh();
                        }}
                      >
                        Return to Setup Overview
                      </button>
                    )}
                  </div>
                </div>
              )}
            </>
          )}
        </section>
      </div>
    </div>
  );
}
