import type { Environment } from "../../api/flagApi";
import {
  CreateIcon,
  GuideCreateIcon,
  GuideDeployIcon,
  GuideMonitorIcon,
  GuideRolloutIcon,
} from "./icons";

type ComposerSectionProps = {
  appName: string;
  selectedEnvironment: Environment;
  keyInput: string;
  creating: boolean;
  onKeyInputChange: (value: string) => void;
  onCreate: () => void;
};

const WORKFLOW_STEPS = [
  { label: "Create Key", Icon: GuideCreateIcon },
  { label: "Safe Deploy", Icon: GuideDeployIcon },
  { label: "Gradual Rollout", Icon: GuideRolloutIcon },
  { label: "Monitor Impact", Icon: GuideMonitorIcon },
] as const;

function ComposerSection({
  appName,
  selectedEnvironment,
  keyInput,
  creating,
  onKeyInputChange,
  onCreate,
}: ComposerSectionProps) {
  return (
    <section className="composer panel">
      <article className="create-panel">
        <h2>Create New Flag</h2>
        <p className="panel-copy">
          Add a new flag key. The flag will be created as <strong>disabled</strong> by default in{" "}
          <strong>{selectedEnvironment}</strong> for <strong>{appName || "default"}</strong>.
        </p>

        <div className="create-row">
          <input
            value={keyInput}
            onChange={(event) => onKeyInputChange(event.target.value)}
            placeholder="checkout_redesign"
            aria-label="Flag key"
          />

          <button className="create-cta" onClick={onCreate} disabled={creating || !keyInput.trim()}>
            <CreateIcon aria-hidden="true" />
            <span>{creating ? "Creating" : "Create"}</span>
            <small>New Flag</small>
          </button>
        </div>

        <p className="hint">Use lowercase and underscores for predictable naming across services.</p>
      </article>

      <article className="guide">
        <h2>Release Workflow</h2>
        <ul className="guide-list">
          {WORKFLOW_STEPS.map(({ label, Icon }) => (
            <li key={label}>
              <Icon aria-hidden="true" />
              <span>{label}</span>
            </li>
          ))}
        </ul>
      </article>
    </section>
  );
}

export default ComposerSection;
