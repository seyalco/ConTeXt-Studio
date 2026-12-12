import { json, payload } from "../api";
import type { SessionStatus } from "../LoginScreen";

export function StudioTopbar({
  theme,
  toggleTheme,
  saving,
  dirty,
  loaded,
  hasBook,
  building,
  mode,
  target,
  focusMode,
  onToggleFocus,
  mobileNavOpen,
  onToggleMobileNav,
  session,
  onOpenTeam,
  onSave,
  onBuild,
}: {
  theme: string;
  toggleTheme: () => void;
  saving: boolean;
  dirty: boolean;
  loaded: boolean;
  hasBook: boolean;
  building: boolean;
  mode: string;
  target: "book" | "cover" | "template-cover";
  focusMode: boolean;
  onToggleFocus: () => void;
  mobileNavOpen: boolean;
  onToggleMobileNav: () => void;
  session?: SessionStatus;
  onOpenTeam: () => void;
  onSave: () => void;
  onBuild: () => void;
}) {
  return (
    <header className="topbar">
      <div className="topbar-start">
        <button
          type="button"
          className="button secondary mobile-menu-toggle"
          aria-label="Toggle workspace navigation"
          aria-expanded={mobileNavOpen}
          onClick={onToggleMobileNav}
        >
          ☰
        </button>
        <a className="brand" href="/">
          <img
            className="brand-mark"
            src="/logo.png"
            alt=""
            width="32"
            height="32"
          />
          <span>
            ConTeXt <b>Studio</b>
          </span>
        </a>
      </div>

      <div className="top-actions">
        {mode === "writing" && (
          <button
            type="button"
            className="button secondary focus-toggle"
            aria-pressed={focusMode}
            title="Toggle distraction-free writing focus (Ctrl+\)"
            onClick={onToggleFocus}
          >
            {focusMode ? "Split preview" : "Focus"}
          </button>
        )}

        <button
          className="button secondary theme-toggle"
          aria-label="Dark mode"
          aria-pressed={theme === "dark"}
          title={
            theme === "dark" ? "Switch to light mode" : "Switch to dark mode"
          }
          onClick={toggleTheme}
        >
          {theme === "dark" ? (
            <svg viewBox="0 0 24 24" aria-hidden="true">
              <circle cx="12" cy="12" r="4" />
              <path d="M12 2v2m0 16v2M2 12h2m16 0h2M5 5l1.5 1.5m11 11L19 19M5 19l1.5-1.5m11-11L19 5" />
            </svg>
          ) : (
            <svg viewBox="0 0 24 24" aria-hidden="true">
              <path d="M20.7 14.2A9 9 0 0 1 9.8 3.3 9 9 0 1 0 20.7 14.2Z" />
            </svg>
          )}
        </button>

        <span className="save-status" role="status">
          {saving
            ? "Saving…"
            : dirty
              ? "Unsaved changes"
              : loaded
                ? "All changes saved"
                : "Loading…"}
        </span>

        {session?.required && (
          <>
            <button
              type="button"
              className="button secondary"
              onClick={onOpenTeam}
            >
              {session.role === "admin" ? "Team & Access" : "Account"}
            </button>
            <button
              className="button secondary"
              title={
                session.username
                  ? `Signed in as ${session.username}`
                  : "Sign out"
              }
              onClick={() => {
                void json("/api/auth/logout", payload("POST", {}))
                  .catch(() => undefined)
                  .finally(() => window.location.reload());
              }}
            >
              Sign out
            </button>
          </>
        )}

        <button
          className="button secondary"
          disabled={!hasBook || saving}
          onClick={onSave}
        >
          Save changes
        </button>

        {mode !== "build" && (
          <button
            className="button primary"
            disabled={!hasBook || saving || building}
            onClick={onBuild}
          >
            {building
              ? "Building…"
              : target === "book"
                ? "Build PDF"
                : "Preview cover"}
          </button>
        )}
      </div>
    </header>
  );
}
