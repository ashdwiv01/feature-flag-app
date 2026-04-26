import type { Flag } from "../../api/flagApi";
import { FlagGlyphIcon } from "./icons";

type FlagsSectionProps = {
  appName: string;
  flags: Flag[];
  selectedEnvironment: string;
  loading: boolean;
  isEnvironmentSwitching: boolean;
  togglingKey: string | null;
  deletingKey: string | null;
  onToggle: (flag: Flag) => void;
  onDelete: (flag: Flag) => void;
};

function FlagsSection({
  appName,
  flags,
  selectedEnvironment,
  loading,
  isEnvironmentSwitching,
  togglingKey,
  deletingKey,
  onToggle,
  onDelete,
}: FlagsSectionProps) {
  return (
    <section className="panel">
      <div className="panel-header">
        <h2>Current Flags</h2>
        <span className="pill">{flags.length}</span>
      </div>

      {loading && isEnvironmentSwitching ? (
        <div className="panel-loader" role="status" aria-live="polite">
          <span className="spinner" aria-hidden="true" />
          <span>Switching to {selectedEnvironment}...</span>
        </div>
      ) : null}

      {!loading && flags.length === 0 ? (
        <p className="empty-state">No flags yet. Create your first feature flag to get started.</p>
      ) : null}

      {!loading || !isEnvironmentSwitching ? (
        <ul className="flag-list">
          {flags.map((flag) => (
            <li key={flag.key} className="flag-item">
              <div className="flag-main">
                <span className="flag-glyph" aria-hidden="true">
                  <FlagGlyphIcon />
                </span>
                <div>
                  <p className="flag-key">{flag.key}</p>
                  <p className="flag-meta">
                    App: {appName} • Environment: {flag.environment}
                  </p>
                </div>
              </div>

              <div className="flag-controls">
                <button
                  type="button"
                  className={flag.enabled ? "toggle-switch on" : "toggle-switch off"}
                  onClick={() => onToggle(flag)}
                  disabled={togglingKey === flag.key}
                  aria-label={`Toggle ${flag.key}`}
                >
                  <span className="toggle-track">
                    <span className="toggle-thumb" />
                  </span>
                  <span className="toggle-text">
                    {togglingKey === flag.key ? "Updating..." : flag.enabled ? "Enabled" : "Disabled"}
                  </span>
                </button>
                <button
                  type="button"
                  className="delete-button"
                  onClick={() => onDelete(flag)}
                  disabled={deletingKey === flag.key || togglingKey === flag.key}
                  aria-label={`Delete ${flag.key}`}
                >
                  {deletingKey === flag.key ? "Deleting..." : "Delete"}
                </button>
              </div>
            </li>
          ))}
        </ul>
      ) : null}
    </section>
  );
}

export default FlagsSection;
