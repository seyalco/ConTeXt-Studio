import { useEffect, useState } from "react";
import { apiURL, json, payload } from "../api";
import { folderPath } from "../AssetFolders";
import type { Template } from "../types";

export type AlpConfig = {
  design_log_dir: string;
  export_remote: string;
  raw_remote: string;
  allowed_actors: string;
  max_backups: number;
  author: string;
};

export type AlpToolStatus = {
  name: string;
  found: boolean;
  path?: string;
};

export type AlpAssetRecord = {
  id: string;
  name: string;
  media_type: string;
  size: number;
  sha256: string;
  relative_path: string;
  ledger_path: string;
  export_url: string;
  context_snippet: string;
  version: number;
  status: string;
  in_use: boolean;
};

export type AlpStatus = {
  config: AlpConfig;
  configured: boolean;
  tools: AlpToolStatus[];
  assets: AlpAssetRecord[];
  ledger_count: number;
};

type SyncResult = {
  direction: string;
  verified: number;
  synced: number;
  skipped: number;
  errors?: string[];
  log: string;
};

async function copyText(text: string): Promise<boolean> {
  try {
    if (navigator.clipboard?.writeText) {
      await navigator.clipboard.writeText(text);
      return true;
    }
  } catch {
    // fall through to textarea fallback
  }
  try {
    const el = document.createElement("textarea");
    el.value = text;
    el.style.position = "fixed";
    el.style.opacity = "0";
    document.body.appendChild(el);
    el.select();
    const ok = document.execCommand("copy");
    document.body.removeChild(el);
    return ok;
  } catch {
    return false;
  }
}

export function AlpSyncPanel({
  template,
  bookID,
  revision,
  onUploadToFolder,
  onDeleteAsset,
  onAssignFolder,
  onNotify,
  onError,
}: {
  template: Template;
  bookID: string;
  revision: number;
  onUploadToFolder: (file: File, targetFolderID: string) => Promise<void>;
  onDeleteAsset: (id: string) => Promise<void>;
  onAssignFolder: (assetID: string, folderID: string) => void;
  onNotify: (msg: string) => void;
  onError: (msg: string) => void;
}) {
  const [status, setStatus] = useState<AlpStatus>();
  const [exportRemote, setExportRemote] = useState("");
  const [rawRemote, setRawRemote] = useState("");
  const [author, setAuthor] = useState("@context-studio");
  const [allowedActors, setAllowedActors] = useState("github-actions[bot]");
  const [maxBackups, setMaxBackups] = useState(3);

  const [targetFolder, setTargetFolder] = useState("");
  const [busy, setBusy] = useState(false);
  const [uploading, setUploading] = useState(false);
  const [deletingID, setDeletingID] = useState("");
  const [syncLog, setSyncLog] = useState("");
  const [copiedKey, setCopiedKey] = useState("");
  const [query, setQuery] = useState("");

  const folders = template.folders || [];

  async function refresh() {
    try {
      const next = await json<AlpStatus>("/api/alp/status");
      setStatus(next);
      setExportRemote(next.config.export_remote || "");
      setRawRemote(next.config.raw_remote || "");
      setAuthor(next.config.author || "@context-studio");
      setAllowedActors(next.config.allowed_actors || "github-actions[bot]");
      setMaxBackups(next.config.max_backups ?? 3);
    } catch (e) {
      onError(e instanceof Error ? e.message : String(e));
    }
  }

  useEffect(() => {
    void refresh();
  }, [revision]);

  async function saveConfig() {
    setBusy(true);
    try {
      const next = await json<AlpStatus>(
        "/api/alp/config",
        payload("PUT", {
          design_log_dir: status?.config.design_log_dir || "design-log",
          export_remote: exportRemote.trim(),
          raw_remote: rawRemote.trim(),
          author: author.trim(),
          allowed_actors: allowedActors.trim(),
          max_backups: maxBackups,
        }),
      );
      setStatus(next);
      onNotify("Saved S3 sync address & updated design-log/ ALP ledgers.");
    } catch (e) {
      onError(e instanceof Error ? e.message : String(e));
    } finally {
      setBusy(false);
    }
  }

  async function runSync(direction: "verify" | "pull" | "push") {
    setBusy(true);
    try {
      const res = await json<{ result: SyncResult; status: AlpStatus }>(
        "/api/alp/sync",
        payload("POST", { direction }),
      );
      setStatus(res.status);
      setSyncLog(res.result.log || "Done.");
      if (res.result.errors?.length) {
        onError(res.result.errors[0]);
      } else if (direction === "verify") {
        onNotify(
          `Verified ${res.result.verified} binary asset(s) against SHA-256 ledgers.`,
        );
      } else if (direction === "push") {
        onNotify(`Pushed ${res.result.synced} binary asset(s) to S3.`);
      } else {
        onNotify(
          `ALP sync complete (${res.result.synced} synced, ${res.result.verified} up-to-date).`,
        );
      }
    } catch (e) {
      onError(e instanceof Error ? e.message : String(e));
    } finally {
      setBusy(false);
    }
  }

  async function handleCopy(key: string, value: string, label: string) {
    const ok = await copyText(value);
    if (ok) {
      setCopiedKey(key);
      onNotify(`Copied ${label}: ${value}`);
      window.setTimeout(() => {
        setCopiedKey((cur) => (cur === key ? "" : cur));
      }, 1800);
    } else {
      onError("Could not access clipboard; select and copy the path manually.");
    }
  }

  const assets = (status?.assets || []).filter((a) => {
    const q = query.trim().toLowerCase();
    if (!q) return true;
    return (
      a.name.toLowerCase().includes(q) ||
      a.relative_path.toLowerCase().includes(q) ||
      a.ledger_path.toLowerCase().includes(q)
    );
  });

  const targetPreview = targetFolder
    ? `sources/folders/${folderPath(folders, targetFolder)}/`
    : "sources/images/ (or sources/fonts/ for TTF/OTF)";

  return (
    <div className="alp-panel">
      <section className="panel stage-form alp-config-card">
        <div className="library-heading">
          <div>
            <span className="eyebrow">ASSET LEDGER PROTOCOL · GIT ALP</span>
            <h3>S3 Sync &amp; Binary Asset Ledger</h3>
            <p className="helper">
              Keep your Git repository lightweight and bloat-free: ConTeXt
              Studio tracks every image and font with cryptographic{" "}
              <code>SHA-256</code> ledgers under <code>design-log/</code> and
              syncs heavy binaries against your S3 storage address.
            </p>
          </div>
          <div className="alp-tools-strip" aria-label="ALP CLI availability">
            {(status?.tools || []).map((t) => (
              <span
                key={t.name}
                className={`studio-pill ${t.found ? "ready" : "subtle"}`}
                title={t.path || `${t.name} not found on PATH`}
              >
                {t.name}: {t.found ? "PATH" : "optional"}
              </span>
            ))}
          </div>
        </div>

        <div className="alp-form-grid">
          <label className="alp-field-wide">
            S3 Sync Address (<code>EXPORT_REMOTE</code>)
            <input
              aria-label="S3 sync address"
              value={exportRemote}
              placeholder="s3:my-book-assets/exported or https://cdn.example.com/book"
              onChange={(e) => setExportRemote(e.target.value)}
            />
            <small className="helper">
              The S3 bucket/remote or HTTPS mirror this template uses to sync
              exported binaries in <code>design-log/</code>.
            </small>
          </label>

          <label>
            Raw Artwork Remote (<code>RAW_REMOTE</code>, optional)
            <input
              aria-label="Raw storage remote"
              value={rawRemote}
              placeholder="dropbox:my-book/raw"
              onChange={(e) => setRawRemote(e.target.value)}
            />
          </label>

          <label>
            Author Handle (<code>AUTHOR</code>)
            <input
              aria-label="ALP author handle"
              value={author}
              placeholder="@your-handle"
              onChange={(e) => setAuthor(e.target.value)}
            />
          </label>
        </div>

        <div className="actions">
          <button
            type="button"
            className="button primary"
            disabled={busy}
            onClick={() => void saveConfig()}
          >
            {busy ? "Saving…" : "Save S3 sync address"}
          </button>
          <button
            type="button"
            className="button secondary"
            disabled={busy}
            onClick={() => void runSync("verify")}
          >
            Verify SHA-256 ledgers
          </button>
          <button
            type="button"
            className="button secondary"
            disabled={busy || !exportRemote.trim()}
            onClick={() => void runSync("pull")}
          >
            Sync from S3
          </button>
          <button
            type="button"
            className="button secondary"
            disabled={busy || !exportRemote.trim()}
            onClick={() => void runSync("push")}
          >
            Push to S3
          </button>
          <a
            className="button secondary"
            href={apiURL(`/api/export/${bookID}?revision=${revision}&alp=1`)}
            download
          >
            Export lightweight Git ZIP (ALP)
          </a>
        </div>

        {syncLog && (
          <details open className="alp-sync-log">
            <summary>ALP verification &amp; sync output</summary>
            <pre>{syncLog}</pre>
          </details>
        )}
      </section>

      <section className="panel stage-form alp-assets-card">
        <div className="library-heading">
          <div>
            <h3>
              Tracked Binary Files in <code>sources/</code> (
              {status?.ledger_count ?? 0})
            </h3>
            <p className="helper">
              Upload or remove images and fonts graphically. Every file maps to
              its exact relative path under <code>sources/</code> and gets a
              copyable ConTeXt import command plus a <code>design-log/</code>{" "}
              ledger.
            </p>
          </div>
          <div className="library-actions">
            <input
              className="asset-search"
              aria-label="Filter ALP assets"
              placeholder="Filter by name or sources/ path…"
              value={query}
              onChange={(e) => setQuery(e.target.value)}
            />
          </div>
        </div>

        <div className="alp-upload-bar">
          <label>
            Destination folder under <code>sources/</code>
            <select
              aria-label="Destination sources folder"
              value={targetFolder}
              onChange={(e) => setTargetFolder(e.target.value)}
            >
              <option value="">
                Default (sources/images/ or sources/fonts/)
              </option>
              {folders.map((f) => (
                <option key={f.id} value={f.id}>
                  sources/folders/{folderPath(folders, f.id)}/
                </option>
              ))}
            </select>
          </label>
          <div className="alp-upload-action">
            <small className="helper">
              Next upload path: <code>{targetPreview}</code>
            </small>
            <label className="button primary upload-label">
              {uploading ? "Uploading…" : "Upload binary file to sources/"}
              <input
                type="file"
                aria-label="Upload binary asset to sources"
                accept="image/png,image/jpeg,.ttf,.otf"
                disabled={uploading}
                onChange={async (event) => {
                  const file = event.target.files?.[0];
                  if (!file) return;
                  setUploading(true);
                  try {
                    await onUploadToFolder(file, targetFolder);
                    await refresh();
                  } catch (err) {
                    onError(err instanceof Error ? err.message : String(err));
                  } finally {
                    setUploading(false);
                    event.target.value = "";
                  }
                }}
              />
            </label>
          </div>
        </div>

        {!assets.length ? (
          <p className="empty">
            No binary files found yet. Upload a PNG, JPEG, TTF, or OTF file
            above to place it under <code>sources/</code> and track it with{" "}
            <code>git alp</code>.
          </p>
        ) : (
          <div className="alp-asset-list">
            {assets.map((asset) => {
              const isImage = asset.media_type.startsWith("image/");
              const pathKey = `path:${asset.id}`;
              const codeKey = `code:${asset.id}`;
              return (
                <article key={asset.id} className="alp-asset-row">
                  <div className="alp-asset-thumb">
                    {isImage ? (
                      <img src={apiURL(`/api/assets/${asset.id}`)} alt="" />
                    ) : (
                      <span className="alp-font-badge">FONT</span>
                    )}
                  </div>

                  <div className="alp-asset-meta">
                    <div className="alp-asset-title">
                      <strong dir="auto">{asset.name}</strong>
                      <span
                        className={`studio-pill ${asset.status === "verified" ? "ready" : "subtle"}`}
                      >
                        v{asset.version} · {asset.status}
                      </span>
                      {asset.in_use && (
                        <span className="studio-pill subtle">In use</span>
                      )}
                    </div>

                    <div className="alp-path-line">
                      <small>Relative path:</small>
                      <code className="alp-rel-path">{asset.relative_path}</code>
                    </div>
                    <div className="alp-path-line">
                      <small>ConTeXt import:</small>
                      <code className="alp-snippet">{asset.context_snippet}</code>
                    </div>
                    <div className="alp-submeta">
                      <span>{Math.ceil(asset.size / 1024)} KiB</span>
                      <span>
                        SHA-256: <code>{asset.sha256.slice(0, 12)}…</code>
                      </span>
                      <span>
                        Ledger: <code>{asset.ledger_path}</code>
                      </span>
                      {asset.export_url !== "NONE" && (
                        <span>
                          S3: <code>{asset.export_url}</code>
                        </span>
                      )}
                    </div>
                  </div>

                  <div className="alp-asset-controls">
                    <select
                      aria-label={`Sources folder for ${asset.name}`}
                      value={template.asset_folders?.[asset.id] || ""}
                      onChange={(e) => {
                        onAssignFolder(asset.id, e.target.value);
                        window.setTimeout(() => void refresh(), 250);
                      }}
                    >
                      <option value="">Default sources/</option>
                      {folders.map((f) => (
                        <option key={f.id} value={f.id}>
                          folders/{folderPath(folders, f.id)}
                        </option>
                      ))}
                    </select>

                    <div className="alp-row-buttons">
                      <button
                        type="button"
                        className="button secondary compact"
                        aria-label={`Copy relative path for ${asset.name}`}
                        onClick={() =>
                          void handleCopy(
                            pathKey,
                            asset.relative_path,
                            "relative path",
                          )
                        }
                      >
                        {copiedKey === pathKey ? "Copied!" : "Copy path"}
                      </button>
                      <button
                        type="button"
                        className="button secondary compact"
                        aria-label={`Copy ConTeXt import for ${asset.name}`}
                        onClick={() =>
                          void handleCopy(
                            codeKey,
                            asset.context_snippet,
                            "ConTeXt code",
                          )
                        }
                      >
                        {copiedKey === codeKey ? "Copied!" : "Copy TeX"}
                      </button>
                      <button
                        type="button"
                        className="button secondary compact danger-outline"
                        aria-label={`Delete ${asset.name}`}
                        disabled={asset.in_use || deletingID === asset.id}
                        title={
                          asset.in_use
                            ? "Detach this asset from books/templates before removing"
                            : "Delete file and remove its ALP ledger"
                        }
                        onClick={async () => {
                          setDeletingID(asset.id);
                          try {
                            await onDeleteAsset(asset.id);
                            await refresh();
                          } catch (err) {
                            onError(
                              err instanceof Error ? err.message : String(err),
                            );
                          } finally {
                            setDeletingID("");
                          }
                        }}
                      >
                        {deletingID === asset.id ? "Removing…" : "Delete"}
                      </button>
                    </div>
                  </div>
                </article>
              );
            })}
          </div>
        )}
      </section>
    </div>
  );
}
