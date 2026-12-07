import { useEffect, useState, type FormEvent } from "react";
import { json, payload } from "../api";
import type { SessionStatus } from "../LoginScreen";

type UserAccount = {
  id: string;
  username: string;
  role: "admin" | "member" | "viewer";
  disabled: boolean;
  created_at: string;
};

type AuditEntry = {
  time: string;
  actor: string;
  action: string;
  target?: string;
  detail?: string;
  remote?: string;
  ok: boolean;
};

export function TeamDrawer({
  session,
  onClose,
}: {
  session: SessionStatus;
  onClose: () => void;
}) {
  const isAdmin = session.role === "admin";
  const [users, setUsers] = useState<UserAccount[]>([]);
  const [audit, setAudit] = useState<AuditEntry[]>([]);
  const [tab, setTab] = useState<"account" | "users" | "audit">(
    isAdmin ? "users" : "account",
  );
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");
  const [busy, setBusy] = useState(false);

  // Password form
  const [currentPassword, setCurrentPassword] = useState("");
  const [newPassword, setNewPassword] = useState("");

  // Create user form
  const [newUsername, setNewUsername] = useState("");
  const [newUserPassword, setNewUserPassword] = useState("");
  const [newUserRole, setNewUserRole] = useState<"admin" | "member" | "viewer">("member");

  async function loadAdminData() {
    if (!isAdmin) return;
    try {
      const [u, a] = await Promise.all([
        json<UserAccount[]>("/api/auth/users"),
        json<AuditEntry[]>("/api/auth/audit"),
      ]);
      setUsers(u);
      setAudit(a);
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    }
  }

  useEffect(() => {
    void loadAdminData();
  }, [isAdmin]);

  async function changePassword(e: FormEvent) {
    e.preventDefault();
    setBusy(true);
    setError("");
    setNotice("");
    try {
      await json(
        "/api/auth/password",
        payload("POST", { current: currentPassword, next: newPassword }),
      );
      setCurrentPassword("");
      setNewPassword("");
      setNotice("Password updated. Other active sessions were revoked.");
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err));
    } finally {
      setBusy(false);
    }
  }

  async function createUser(e: FormEvent) {
    e.preventDefault();
    setBusy(true);
    setError("");
    setNotice("");
    try {
      await json(
        "/api/auth/users",
        payload("POST", {
          username: newUsername,
          password: newUserPassword,
          role: newUserRole,
        }),
      );
      setNewUsername("");
      setNewUserPassword("");
      setNotice("Team account created.");
      await loadAdminData();
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err));
    } finally {
      setBusy(false);
    }
  }

  async function updateRole(id: string, role: string) {
    setError("");
    try {
      await json(`/api/auth/users/${id}/role`, payload("POST", { role }));
      await loadAdminData();
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err));
    }
  }

  async function toggleDisabled(id: string, disabled: boolean) {
    setError("");
    try {
      await json(`/api/auth/users/${id}/state`, payload("POST", { disabled }));
      await loadAdminData();
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err));
    }
  }

  async function removeUser(id: string) {
    setError("");
    try {
      await json(`/api/auth/users/${id}`, payload("DELETE", {}));
      await loadAdminData();
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err));
    }
  }

  return (
    <div className="studio-modal-backdrop" role="dialog" aria-modal="true" aria-labelledby="team-heading">
      <div className="panel stage-form studio-modal wide">
        <div className="modal-head">
          <div>
            <span className="eyebrow">TEAM &amp; ACCESS SECURITY</span>
            <h2 id="team-heading">
              Signed in as {session.username || "user"} ({session.role || "member"})
            </h2>
          </div>
          <button type="button" className="button secondary" onClick={onClose}>
            Close
          </button>
        </div>

        <div className="tabs" role="tablist">
          {isAdmin && (
            <button
              type="button"
              className={`tab${tab === "users" ? " active" : ""}`}
              onClick={() => setTab("users")}
            >
              Team accounts ({users.length})
            </button>
          )}
          <button
            type="button"
            className={`tab${tab === "account" ? " active" : ""}`}
            onClick={() => setTab("account")}
          >
            Change password
          </button>
          {isAdmin && (
            <button
              type="button"
              className={`tab${tab === "audit" ? " active" : ""}`}
              onClick={() => setTab("audit")}
            >
              Security audit ({audit.length})
            </button>
          )}
        </div>

        {error && (
          <p className="build-message error" role="alert">
            {error}
          </p>
        )}
        {notice && (
          <p className="notice" role="status">
            {notice}
          </p>
        )}

        {tab === "account" && (
          <form className="studio-stack" onSubmit={changePassword}>
            <label>
              Current password
              <input
                type="password"
                aria-label="Current password"
                required
                value={currentPassword}
                onChange={(e) => setCurrentPassword(e.target.value)}
              />
            </label>
            <label>
              New password (minimum 8 characters)
              <input
                type="password"
                aria-label="New password"
                minLength={8}
                required
                value={newPassword}
                onChange={(e) => setNewPassword(e.target.value)}
              />
            </label>
            <div>
              <button className="button primary" type="submit" disabled={busy}>
                {busy ? "Updating…" : "Update password"}
              </button>
            </div>
          </form>
        )}

        {isAdmin && tab === "users" && (
          <div className="studio-stack">
            <form className="inline-create-user" onSubmit={createUser}>
              <label>
                Username
                <input
                  aria-label="New account username"
                  required
                  value={newUsername}
                  onChange={(e) => setNewUsername(e.target.value)}
                  placeholder="editor"
                />
              </label>
              <label>
                Temporary password
                <input
                  type="password"
                  aria-label="New account password"
                  minLength={8}
                  required
                  value={newUserPassword}
                  onChange={(e) => setNewUserPassword(e.target.value)}
                  placeholder="8+ characters"
                />
              </label>
              <label>
                Role
                <select
                  aria-label="New account role"
                  value={newUserRole}
                  onChange={(e) =>
                    setNewUserRole(e.target.value as "admin" | "member" | "viewer")
                  }
                >
                  <option value="member">Member (write &amp; build)</option>
                  <option value="viewer">Viewer (read-only)</option>
                  <option value="admin">Admin (full control)</option>
                </select>
              </label>
              <button className="button primary" type="submit" disabled={busy}>
                Add member
              </button>
            </form>

            <div className="team-user-list">
              {users.map((u) => (
                <div className="team-user-row" key={u.id}>
                  <div>
                    <strong>{u.username}</strong>{" "}
                    {u.disabled && <span className="studio-pill subtle">Disabled</span>}
                  </div>
                  <div className="team-user-controls">
                    <select
                      aria-label={`Role for ${u.username}`}
                      value={u.role}
                      onChange={(e) => void updateRole(u.id, e.target.value)}
                    >
                      <option value="admin">Admin</option>
                      <option value="member">Member</option>
                      <option value="viewer">Viewer</option>
                    </select>
                    <button
                      type="button"
                      className="button secondary compact"
                      onClick={() => void toggleDisabled(u.id, !u.disabled)}
                    >
                      {u.disabled ? "Enable" : "Disable"}
                    </button>
                    <button
                      type="button"
                      className="button secondary compact danger-outline"
                      onClick={() => void removeUser(u.id)}
                    >
                      Delete
                    </button>
                  </div>
                </div>
              ))}
            </div>
          </div>
        )}

        {isAdmin && tab === "audit" && (
          <div className="audit-list">
            {audit.slice(0, 50).map((ev, idx) => (
              <div className="audit-row" key={idx}>
                <code>{ev.time}</code>
                <strong>{ev.actor}</strong>
                <span>
                  {ev.action}
                  {ev.target ? ` → ${ev.target}` : ""}
                </span>
                <span className={ev.ok ? "studio-pill ready" : "studio-pill subtle"}>
                  {ev.ok ? "OK" : "DENIED"}
                </span>
              </div>
            ))}
          </div>
        )}
      </div>
    </div>
  );
}
