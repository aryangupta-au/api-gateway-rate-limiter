import type { MetricsSnapshot } from "../types";

/** Dependency-free SVG bar chart of request outcomes. */
export default function UsageChart({ metrics }: { metrics: MetricsSnapshot }) {
  const series = [
    { label: "Allowed", value: metrics.allowed, colour: "#2563eb" },
    { label: "Rate limited", value: metrics.rate_limited, colour: "#d97706" },
    { label: "Unauthorised", value: metrics.unauthorised, colour: "#dc2626" },
    { label: "Upstream errors", value: metrics.upstream_errors, colour: "#7c3aed" },
  ];
  const max = Math.max(1, ...series.map((s) => s.value));
  const width = 560;
  const barHeight = 26;
  const gap = 14;
  const height = series.length * (barHeight + gap) + 8;

  return (
    <svg
      viewBox={`0 0 ${width} ${height}`}
      role="img"
      aria-label="Bar chart of gateway request outcomes"
      className="usage-chart"
    >
      {series.map((item, index) => {
        const y = index * (barHeight + gap) + 4;
        const barWidth = Math.max(2, (item.value / max) * (width - 190));
        return (
          <g key={item.label}>
            <text x="0" y={y + barHeight / 2 + 4} className="chart-label">
              {item.label}
            </text>
            <rect x="140" y={y} width={barWidth} height={barHeight} rx="6" fill={item.colour} />
            <text x={148 + barWidth} y={y + barHeight / 2 + 4} className="chart-value">
              {item.value}
            </text>
          </g>
        );
      })}
    </svg>
  );
}
