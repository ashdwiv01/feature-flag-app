import { DisabledIcon, EnabledIcon, TotalFlagsIcon } from "./icons";

type StatsGridProps = {
  total: number;
  enabled: number;
  disabled: number;
};

function StatsGrid({ total, enabled, disabled }: StatsGridProps) {
  return (
    <section className="stats-grid">
      <article className="stat-card total">
        <p className="stat-value">{total}</p>
        <p className="stat-label">
          Total Flags
          <TotalFlagsIcon aria-hidden="true" />
        </p>
      </article>

      <article className="stat-card enabled">
        <p className="stat-value">{enabled}</p>
        <p className="stat-label">
          Enabled
          <EnabledIcon aria-hidden="true" />
        </p>
      </article>

      <article className="stat-card disabled">
        <p className="stat-value">{disabled}</p>
        <p className="stat-label">
          Disabled
          <DisabledIcon aria-hidden="true" />
        </p>
      </article>
    </section>
  );
}

export default StatsGrid;
