import type { PolicyRecord } from "../types";

function describe(policy: PolicyRecord): string {
  if (policy.Algorithm === "token_bucket") {
    return `${policy.Capacity} burst, refill ${policy.RefillPerSecond}/s`;
  }
  return `${policy.WindowLimit} per ${policy.WindowSeconds}s window`;
}

export default function PoliciesTable({ policies }: { policies: PolicyRecord[] }) {
  if (policies.length === 0) return <p className="empty">No policies yet — the default token bucket applies.</p>;
  return (
    <table className="data-table">
      <thead>
        <tr><th>Policy</th><th>Route</th><th>Method</th><th>Algorithm</th><th>Limit</th><th>Priority</th></tr>
      </thead>
      <tbody>
        {policies.map((policy) => (
          <tr key={policy.ID}>
            <td>{policy.Name}</td>
            <td><code>{policy.RoutePattern}</code></td>
            <td>{policy.Method || "Any"}</td>
            <td>{policy.Algorithm.replace("_", " ")}</td>
            <td>{describe(policy)}</td>
            <td>{policy.Priority}</td>
          </tr>
        ))}
      </tbody>
    </table>
  );
}
