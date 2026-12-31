import type { UsageRecord } from "../types";

const decisionLabel: Record<UsageRecord["decision"], string> = {
  allowed: "Allowed",
  rate_limited: "Rate limited",
  unauthorised: "Unauthorised",
  upstream_error: "Upstream error",
};

export default function RecentRequests({ requests }: { requests: UsageRecord[] }) {
  if (requests.length === 0) return <p className="empty">No requests recorded yet this run.</p>;
  return (
    <table className="data-table">
      <thead>
        <tr><th>Time</th><th>Method</th><th>Path</th><th>Status</th><th>Decision</th><th>Latency</th></tr>
      </thead>
      <tbody>
        {requests.map((req) => (
          <tr key={req.id}>
            <td>{new Date(req.created_at).toLocaleTimeString("en-AU")}</td>
            <td>{req.method}</td>
            <td><code>{req.path}</code></td>
            <td>{req.status_code}</td>
            <td>{decisionLabel[req.decision]}</td>
            <td>{req.latency_ms.toFixed(1)} ms</td>
          </tr>
        ))}
      </tbody>
    </table>
  );
}
