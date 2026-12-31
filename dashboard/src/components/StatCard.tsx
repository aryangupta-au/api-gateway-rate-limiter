interface Props {
  label: string;
  value: string;
  hint: string;
  tone?: "neutral" | "good" | "warn" | "bad";
}

export default function StatCard({ label, value, hint, tone = "neutral" }: Props) {
  return (
    <article className={`stat-card tone-${tone}`}>
      <p className="stat-label">{label}</p>
      <p className="stat-value">{value}</p>
      <p className="stat-hint">{hint}</p>
    </article>
  );
}
