import { useEffect, useState, type FormEvent, type ReactNode } from "react";
import { json, payload } from "./api";

// Mirrors the server's authStatus payload (internal/server/auth.go).
export type SessionStatus = {
  required: boolean;
  needs_setup: boolean;
  authenticated: boolean;
  username?: string;
  role?: string;
};

const EMPTY: SessionStatus = {
  required: false,
  needs_setup: false,
  authenticated: false,
};

// The server stamps `data-auth` on <html> (off | in | out), so the gate needs
// no round trip: an unauthenticated local install paints the workspace
// immediately, and an exposed one shows the form without flashing the app
// first. A missing attribute means something other than our own shell served
// the page (the Vite dev server does), so fall back to asking.
function initialStatus(): SessionStatus | null {
  const state = document.documentElement.dataset.auth;
  if (state === "out") return null;
  if (state === "in") {
    return { required: true, needs_setup: false, authenticated: true };
  }
  if (state === "off") return EMPTY;
  return null;
}

/**
 * Gate in front of the workspace.
 *
 * On a local installation the server reports `required: false` and this renders
 * the app immediately, so nothing changes for the single-user case. On an
 * exposed server it shows first-run setup or the sign-in form, and only mounts
 * the workspace once the server has confirmed a live session.
 */
export function LoginScreen({ children }: { children: ReactNode }) {
  const [status, setStatus] = useState<SessionStatus | null>(initialStatus);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");
  const [confirm, setConfirm] = useState("");

  useEffect(() => {
    // Nothing to learn when the shell already told us the answer.
    if (status !== null) return;
    let alive = true;
    json<SessionStatus>("/api/auth/session")
      .then((next) => {
        if (alive) setStatus(next);
      })
      .catch((cause: unknown) => {
        // Without a status we cannot tell whether the app is open; say so
        // instead of rendering a workspace that will fail every request.
        if (alive) {
          setStatus(EMPTY);
          setError(cause instanceof Error ? cause.message : String(cause));
        }
      });
    return () => {
      alive = false;
    };
    // Runs once on mount: `status` still holds the initial value here, and
    // later updates come from submit(), not from this effect.
  }, []);

  if (status === null) {
    return (
      <div className="auth-shell" role="status">
        <p className="build-message">Checking access…</p>
      </div>
    );
  }

  if (!status.required || status.authenticated) {
    return <>{children}</>;
  }

  const settingUp = status.needs_setup;

  async function submit(event: FormEvent) {
    event.preventDefault();
    setBusy(true);
    setError("");
    try {
      if (settingUp) {
        if (password !== confirm) {
          setError("The two passwords do not match");
          setBusy(false);
          return;
        }
        await json<SessionStatus>(
          "/api/auth/setup",
          payload("POST", { username, password }),
        );
      } else {
        await json<SessionStatus>(
          "/api/auth/login",
          payload("POST", { username, password }),
        );
      }
      // The workspace mounts only after the server confirms the session, so a
      // rejected credential never leaves a half-loaded app behind.
      setStatus({ required: true, needs_setup: false, authenticated: true, username });
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : String(cause));
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className="auth-shell">
      <form className="panel stage-form auth-card" onSubmit={submit}>
        <p className="eyebrow">ConTeXt Studio</p>
        <h2>{settingUp ? "Create the administrator account" : "Sign in"}</h2>
        <p className="auth-hint">
          {settingUp
            ? "This account manages users and is created once, on the first run of an exposed server."
            : "Use the account you were given for this server."}
        </p>

        <label className="field-label" htmlFor="auth-username">
          Username
        </label>
        <input
          id="auth-username"
          name="username"
          autoComplete="username"
          autoFocus
          required
          value={username}
          onChange={(event) => setUsername(event.target.value)}
        />

        <label className="field-label" htmlFor="auth-password">
          Password
        </label>
        <input
          id="auth-password"
          name="password"
          type="password"
          autoComplete={settingUp ? "new-password" : "current-password"}
          required
          minLength={settingUp ? 8 : undefined}
          value={password}
          onChange={(event) => setPassword(event.target.value)}
        />

        {settingUp && (
          <>
            <label className="field-label" htmlFor="auth-confirm">
              Confirm password
            </label>
            <input
              id="auth-confirm"
              name="confirm"
              type="password"
              autoComplete="new-password"
              required
              minLength={8}
              value={confirm}
              onChange={(event) => setConfirm(event.target.value)}
            />
          </>
        )}

        {error && (
          <p className="build-message error" role="alert">
            {error}
          </p>
        )}

        <button className="button primary" type="submit" disabled={busy}>
          {busy ? "Working…" : settingUp ? "Create account" : "Sign in"}
        </button>
      </form>
    </div>
  );
}
