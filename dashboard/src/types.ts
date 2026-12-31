export interface MetricsSnapshot {
  started_at: string;
  uptime_seconds: number;
  total_requests: number;
  allowed: number;
  rate_limited: number;
  unauthorised: number;
  upstream_errors: number;
  average_latency_ms: number;
  by_status_class: Record<string, number>;
  top_routes: Array<{ route: string; count: number }>;
}

export interface CircuitBreakerSnapshot {
  state: "closed" | "open" | "half_open";
  consecutive_failures: number;
  total_rejected: number;
}

export interface UsageRecord {
  id: string;
  api_key_id?: string;
  client_ip: string;
  method: string;
  path: string;
  status_code: number;
  decision: "allowed" | "rate_limited" | "unauthorised" | "upstream_error";
  latency_ms: number;
  created_at: string;
}

export interface UsageResponse {
  metrics: MetricsSnapshot;
  circuit_breaker: CircuitBreakerSnapshot;
  recent_requests: UsageRecord[];
  note: string;
}

export interface ApiKeyRecord {
  id: string;
  name: string;
  prefix: string;
  scopes: string[];
  enabled: boolean;
  created_at: string;
  last_used_at?: string;
}

export interface PolicyRecord {
  ID: string;
  Name: string;
  RoutePattern: string;
  Method: string;
  Algorithm: "token_bucket" | "sliding_window";
  Capacity: number;
  RefillPerSecond: number;
  WindowLimit: number;
  WindowSeconds: number;
  Priority: number;
  Enabled: boolean;
  created_at: string;
  updated_at: string;
}
