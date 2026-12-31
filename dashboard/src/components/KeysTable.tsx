import type { ApiKeyRecord } from "../types";

export default function KeysTable({ keys }: { keys: ApiKeyRecord[] }) {
  if (keys.length === 0) return <p className="empty">No API keys yet. Create one via POST /admin/keys.</p>;
  return (
    <table className="data-table">
      <thead>
        <tr><th>Name</th><th>Prefix</th><th>Scopes</th><th>Status</th><th>Last used</th></tr>
      </thead>
      <tbody>
        {keys.map((key) => (
          <tr key={key.id}>
            <td>{key.name}</td>
            <td><code>{key.prefix}…</code></td>
            <td>{key.scopes.join(", ")}</td>
            <td><span className={key.enabled ? "badge ok" : "badge off"}>{key.enabled ? "Enabled" : "Disabled"}</span></td>
            <td>{key.last_used_at ? new Date(key.last_used_at).toLocaleString("en-AU") : "Never"}</td>
          </tr>
        ))}
      </tbody>
    </table>
  );
}
