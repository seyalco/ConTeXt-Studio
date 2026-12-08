import { apiURL } from "./api";
import { folderPath } from "./AssetFolders";
import { useState } from "react";
import type { Asset, Template } from "./types";

export function MediaPanel({
  assets,
  template,
  totalCount,
  totalBytes,
  usedIDs,
  onUpload,
  onDelete,
  onInsert,
  onNotify,
  onError,
}: {
  assets: Asset[];
  template?: Template;
  totalCount?: number;
  totalBytes?: number;
  usedIDs?: Set<string>;
  onUpload: (file: File) => Promise<void>;
  onDelete?: (id: string) => Promise<void>;
  onInsert: (asset: Asset, caption: string, width: number) => void;
  onNotify?: (message: string) => void;
  onError: (message: string) => void;
}) {
  const [uploading, setUploading] = useState(false);
  const [deleting, setDeleting] = useState(false);
  const [selected, setSelected] = useState("");
  const [caption, setCaption] = useState("");
  const [width, setWidth] = useState(80);
  const [query, setQuery] = useState("");

  const filtered = assets.filter(
    (a) =>
      !query.trim() ||
      a.name.toLowerCase().includes(query.trim().toLowerCase()) ||
      a.id.toLowerCase().includes(query.trim().toLowerCase()),
  );
  const asset = assets.find((a) => a.id === selected);
  const selectedInUse = asset ? (usedIDs?.has(asset.id) ?? false) : false;
  const selectedRelativePath = asset
    ? template?.asset_folders?.[asset.id]
      ? `sources/folders/${folderPath(template.folders || [], template.asset_folders[asset.id])}/${asset.id}`
      : `sources/images/${asset.id}`
    : "";
  const countLabel = totalCount ?? assets.length;
  const mbUsed = (
    (totalBytes ?? assets.reduce((s, a) => s + a.size, 0)) /
    (1024 * 1024)
  ).toFixed(1);

  return (
    <div className="library-panel">
      <div className="library-heading">
        <div>
          <h3>Images &amp; media</h3>
          <p>
            PNG or JPEG · up to 5 MiB per image · {countLabel} / 100 files (
            {mbUsed} / 50 MiB used).
          </p>
        </div>
        <div className="library-actions">
          {assets.length > 2 && (
            <input
              className="asset-search"
              aria-label="Filter images"
              placeholder="Filter images…"
              value={query}
              onChange={(e) => setQuery(e.target.value)}
            />
          )}
          <label className="button secondary upload-label">
            {uploading ? "Uploading…" : "Upload image"}
            <input
              aria-label="Upload image"
              type="file"
              accept="image/png,image/jpeg"
              disabled={uploading}
              onChange={async (event) => {
                const file = event.target.files?.[0];
                if (!file) return;
                setUploading(true);
                try {
                  await onUpload(file);
                } catch (error) {
                  onError(
                    error instanceof Error ? error.message : String(error),
                  );
                } finally {
                  setUploading(false);
                  event.target.value = "";
                }
              }}
            />
          </label>
        </div>
      </div>

      {!filtered.length && (
        <p className="empty">
          {assets.length
            ? "No images match your filter."
            : "Add an image to use it as a figure in your book."}
        </p>
      )}

      <div className="asset-grid">
        {filtered.map((a) => {
          const inUse = usedIDs?.has(a.id) ?? false;
          return (
            <button
              key={a.id}
              className={`asset-card${a.id === selected ? " selected" : ""}`}
              onClick={() => {
                setSelected(a.id);
                setCaption(a.name);
              }}
            >
              <img src={apiURL(`/api/assets/${a.id}`)} alt="" />
              <strong dir="auto">{a.name}</strong>
              <small>
                {a.width} × {a.height} · {Math.ceil(a.size / 1024)} KiB
                {inUse ? " · In use" : ""}
              </small>
            </button>
          );
        })}
      </div>

      {asset && (
        <div className="insertion-form">
          <label>
            Caption
            <input
              aria-label="Figure caption"
              value={caption}
              dir="auto"
              onChange={(e) => setCaption(e.target.value)}
            />
          </label>
          <label>
            Width of text area
            <select
              aria-label="Figure width"
              value={width}
              onChange={(e) => setWidth(Number(e.target.value))}
            >
              {[25, 50, 80, 90, 100].map((n) => (
                <option key={n} value={n}>
                  {n}%
                </option>
              ))}
            </select>
          </label>
          <div className="alp-path-line">
            <small>Relative path:</small>
            <code className="alp-rel-path">{selectedRelativePath}</code>
            <button
              type="button"
              className="button secondary compact"
              onClick={async () => {
                try {
                  await navigator.clipboard.writeText(selectedRelativePath);
                  onNotify?.(`Copied ${selectedRelativePath}`);
                } catch {
                  onNotify?.(selectedRelativePath);
                }
              }}
            >
              Copy path
            </button>
          </div>
          <div className="actions">
            <button
              className="button primary"
              onClick={() => onInsert(asset, caption, width)}
            >
              Insert figure in book
            </button>
            {onDelete && !selectedInUse && (
              <button
                type="button"
                className="button secondary danger-outline"
                aria-label="Remove selected image"
                disabled={deleting}
                onClick={async () => {
                  setDeleting(true);
                  try {
                    await onDelete(asset.id);
                    setSelected("");
                  } catch (err) {
                    onError(err instanceof Error ? err.message : String(err));
                  } finally {
                    setDeleting(false);
                  }
                }}
              >
                {deleting ? "Removing…" : "Remove unused image"}
              </button>
            )}
          </div>
        </div>
      )}
    </div>
  );
}
