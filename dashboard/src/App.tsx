import { useCallback, useEffect, useState } from "react";
import { fetchHealth, fetchKeys, fetchPolicies, fetchUsage, getAdminToken, setAdminToken } from "./api";
import type { ApiKeyRecord, PolicyRecord, UsageResponse } from "./types";
import StatCard from "./components/StatCard";
import UsageChart from "./components/UsageChart";
import KeysTable from "./components/KeysTable";
import PoliciesTable from "./components/PoliciesTable";
import RecentRequests from "./components/RecentRequests";

export default function App() {
  const [usage, setUsage] = useState<UsageResponse | null>(null);
  const [keys, setKeys] = useState<ApiKeyRecord[]>([]);
  const [policies, setPolicies] = useState<PolicyRecord[]>([]);
  const [healthy, setHealthy] = useState<boolean | null>(null);
  const [error, setError] = useState<string>("");
  const [token, setToken] = useState<string>(getAdminToken());

  const refresh = useCallback(async () => {
    try {
      const [usageData, keyData, policyData] = await Promise.all([
        fetchUsage(), fetchKeys(), fetchPolicies(),
      ]);
      setUsage(usageData);
      setKeys(keyData);
      setPolicies(policyData);
      setError("");
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not reach the gateway admin API.");
    }
    try {
      await fetchHealth();
      setHealthy(true);
    } catch {
      setHealthy(false);
    }
  }, []);

  useEffect(() => {
    void refresh();
    const timer = window.setInterval(() => void refresh(), 15000);
    return () => window.clearInterval(timer);
  }, [refresh]);

  const metrics = usage?.metrics;
  const breaker = usage?.circuit_breaker;

  return (
    <main className="layout">
      <header className="page-header">
        <div>
          <p className="eyebrow">API Gateway</p>
          <h1>Rate Limiter Dashboard</h1>
          <p className="subtitle">
            Token-bucket and sliding-window policies, API-key scopes and a circuit
            breaker in front of your upstream service.
          </p>
        </div>
        <span className={healthy ? "badge ok" : "badge off"}>
          {healthy === null ? "Checking…" : healthy ? "Gateway healthy" : "Gateway unreachable"}
        </span>
      </header>

      <section className="token-row" aria-label="Admin token">
        <label htmlFor="admin-token">Admin token</label>
        <input
          id="admin-token"
          type="password"
          value={token}
          placeholder="Only needed when ADMIN_TOKEN is set"
          onChange={(event) => setToken(event.target.value)}
        />
        <button
          type="button"
          onClick={() => { setAdminToken(token); void refresh(); }}
        >
          Apply and refresh
        </button>
      </section>

      {error && <p className="error-banner" role="alert">{error} Is the Go gateway running on port 8080?</p>}

      <section className="stat-grid" aria-label="Gateway statistics">
        <StatCard label="Total requests" value={String(metrics?.total_requests ?? "—")} hint="Since gateway start" />
        <StatCard label="Allowed" value={String(metrics?.allowed ?? "—")} hint="Forwarded to upstream" tone="good" />
        <StatCard label="Rate limited" value={String(metrics?.rate_limited ?? "—")} hint="Returned 429" tone="warn" />
        <StatCard label="Unauthorised" value={String(metrics?.unauthorised ?? "—")} hint="Returned 401 or 403" tone="bad" />
        <StatCard
          label="Circuit breaker"
          value={breaker ? breaker.state.replace("_", " ") : "—"}
          hint={breaker ? `${breaker.total_rejected} fail-fast rejections` : "Waiting for data"}
          tone={breaker?.state === "closed" ? "good" : "warn"}
        />
        <StatCard
          label="Average latency"
          value={metrics ? `${metrics.average_latency_ms.toFixed(1)} ms` : "—"}
          hint="Gateway-side handling time"
        />
      </section>

      <section className="panel">
        <h2>Request outcomes</h2>
        {metrics ? <UsageChart metrics={metrics} /> : <p className="empty">Waiting for gateway data…</p>}
      </section>

      <section className="panel">
        <h2>Rate-limit policies</h2>
        <PoliciesTable policies={policies} />
      </section>

      <section className="panel">
        <h2>API keys</h2>
        <p className="panel-note">Raw keys are never shown — only prefixes, scopes and status.</p>
        <KeysTable keys={keys} />
      </section>

      <section className="panel">
        <h2>Recent requests</h2>
        <RecentRequests requests={usage?.recent_requests ?? []} />
      </section>

      <footer className="page-footer">
        Synthetic sample data is used for local development. Counters reset when the gateway restarts.
      </footer>
    </main>
  );
}
