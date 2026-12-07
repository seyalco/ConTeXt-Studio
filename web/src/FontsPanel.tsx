import { useState } from "react";
import type { Asset } from "./types";

export function FontsPanel({
  fonts,
  attached,
  onUpload,
  onDelete,
  onAttach,
  onCreate,
  onError,
}: {
  fonts: Asset[];
  attached: string[];
  onUpload: (file: File) => Promise<void>;
  onDelete?: (id: string) => Promise<void>;
  onAttach: (ids: string[]) => void;
  onCreate: (main: string, emoji: string) => void;
  onError: (error: string) => void;
}) {
  const [uploading, setUploading] = useState(false);
  const [main, setMain] = useState("");
  const [emoji, setEmoji] = useState("");

  return (
    <div className="font-panel">
      <h3>Template fonts</h3>
      <p className="helper">
        Fonts stay with the template. Upload TTF or OTF files (up to 5 MiB);
        attached fonts travel with builds and exports. Host-installed fonts are
        separate.
      </p>
      <label className="button secondary upload-label">
        {uploading ? "Uploading…" : "Upload font"}
        <input
          type="file"
          aria-label="Upload font"
          accept=".ttf,.otf"
          disabled={uploading}
          onChange={async (event) => {
            const file = event.target.files?.[0];
            if (!file) return;
            setUploading(true);
            try {
              await onUpload(file);
            } catch (error) {
              onError(error instanceof Error ? error.message : String(error));
            } finally {
              setUploading(false);
              event.target.value = "";
            }
          }}
        />
      </label>
      <div className="font-list">
        {fonts.map((font) => {
          const isAttached = attached.includes(font.id);
          return (
            <div className="font-item-row" key={font.id}>
              <label className="font-item">
                <input
                  type="checkbox"
                  checked={isAttached}
                  onChange={(e) =>
                    onAttach(
                      e.target.checked
                        ? [...attached, font.id]
                        : attached.filter((id) => id !== font.id),
                    )
                  }
                />
                <span>
                  <strong dir="auto">{font.name}</strong>
                  <code>{font.id}</code>
                </span>
              </label>
              {onDelete && !isAttached && (
                <button
                  type="button"
                  className="button secondary compact"
                  aria-label={`Delete font ${font.name}`}
                  onClick={() =>
                    void onDelete(font.id).catch((e) =>
                      onError(e instanceof Error ? e.message : String(e)),
                    )
                  }
                >
                  Remove
                </button>
              )}
            </div>
          );
        })}
      </div>
      <details>
        <summary>Persian + emoji starter (AdvancedKit)</summary>
        <p className="helper">
          Create a separate template using AdvancedKit's shaping, bidi and
          fallback settings. Choose Vazirmatn or a compatible Persian font.
          Emoji is optional and needs a suitable emoji font.
        </p>
        <div className="insertion-form">
          <label>
            Main Persian font
            <select
              aria-label="Main Persian font"
              value={main}
              onChange={(e) => setMain(e.target.value)}
            >
              <option value="">Choose uploaded font</option>
              {fonts.map((f) => (
                <option key={f.id} value={f.id}>
                  {f.name}
                </option>
              ))}
            </select>
          </label>
          <label>
            Emoji fallback font
            <select
              aria-label="Emoji fallback font"
              value={emoji}
              onChange={(e) => setEmoji(e.target.value)}
            >
              <option value="">No emoji fallback</option>
              {fonts.map((f) => (
                <option key={f.id} value={f.id}>
                  {f.name}
                </option>
              ))}
            </select>
          </label>
          <button
            className="button primary"
            disabled={!main}
            onClick={() => onCreate(main, emoji)}
          >
            Create Persian template
          </button>
        </div>
      </details>
    </div>
  );
}
