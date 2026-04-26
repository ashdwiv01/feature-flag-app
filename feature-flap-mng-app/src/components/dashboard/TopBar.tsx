import type { Environment } from "../../api/flagApi";
import { BrandIcon, MoonIcon, SunIcon } from "./icons";

type TopBarProps = {
  theme: "light" | "dark";
  appName: string;
  selectedEnvironment: Environment;
  onToggleTheme: () => void;
  onAppNameChange: (appName: string) => void;
  onEnvironmentChange: (environment: Environment) => void;
};

function TopBar({
  theme,
  appName,
  selectedEnvironment,
  onToggleTheme,
  onAppNameChange,
  onEnvironmentChange,
}: TopBarProps) {
  return (
    <nav className="topbar">
      <p className="brand">
        <span className="brand-mark" aria-hidden="true">
          <BrandIcon />
        </span>
        <span>Feature Management Console</span>
      </p>
      <div className="topbar-controls">
        <button
          type="button"
          className="theme-toggle"
          onClick={onToggleTheme}
          aria-label="Toggle dark mode"
          aria-pressed={theme === "dark"}
        >
          <span className="sr-only">
            {theme === "dark" ? "Switch to light mode" : "Switch to dark mode"}
          </span>
          <span className={theme === "dark" ? "theme-toggle-track dark" : "theme-toggle-track"}>
            <SunIcon className="sun-icon" aria-hidden="true" />
            <MoonIcon className="moon-icon" aria-hidden="true" />
            <span className="theme-toggle-thumb" aria-hidden="true" />
          </span>
        </button>

        <div className="app-switch">
          <label htmlFor="app-name">App</label>
          <input
            id="app-name"
            value={appName}
            onChange={(event) => onAppNameChange(event.target.value)}
            placeholder="famleys-ecom"
          />
        </div>

        <div className="environment-switch">
          <label htmlFor="environment">Environment</label>
          <select
            id="environment"
            value={selectedEnvironment}
            onChange={(event) => onEnvironmentChange(event.target.value as Environment)}
          >
            <option value="prod">Production</option>
            <option value="staging">Staging</option>
          </select>
        </div>
      </div>
    </nav>
  );
}

export default TopBar;
