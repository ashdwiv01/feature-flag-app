import { useEffect, useMemo, useState } from "react";
import {
  createFlag,
  DEFAULT_APP_NAME,
  deleteFlag,
  getFlags,
  toggleFlag,
  type Environment,
  type Flag,
} from "../api/flagApi";
import ComposerSection from "../components/dashboard/ComposerSection";
import DashboardOrnaments from "../components/dashboard/DashboardOrnaments";
import FlagsSection from "../components/dashboard/FlagsSection";
import StatsGrid from "../components/dashboard/StatsGrid";
import TopBar from "../components/dashboard/TopBar";

type Theme = "light" | "dark";

function resolveInitialTheme(): Theme {
  const saved = window.localStorage.getItem("ff_theme");
  if (saved === "light" || saved === "dark") {
    return saved;
  }
  return window.matchMedia("(prefers-color-scheme: dark)").matches ? "dark" : "light";
}

function extractErrorMessage(error: unknown, fallback: string): string {
  return error instanceof Error ? error.message : fallback;
}

function Dashboard() {
  const [theme, setTheme] = useState<Theme>(resolveInitialTheme);
  const [flags, setFlags] = useState<Flag[]>([]);
  const [appName, setAppName] = useState(DEFAULT_APP_NAME);
  const [selectedEnvironment, setSelectedEnvironment] = useState<Environment>("prod");
  const [keyInput, setKeyInput] = useState("");
  const [loading, setLoading] = useState(true);
  const [creating, setCreating] = useState(false);
  const [togglingKey, setTogglingKey] = useState<string | null>(null);
  const [deletingKey, setDeletingKey] = useState<string | null>(null);
  const [isEnvironmentSwitching, setIsEnvironmentSwitching] = useState(false);
  const [isStale, setIsStale] = useState(false);
  const [cacheWarning, setCacheWarning] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);

  const enabledCount = useMemo(() => flags.filter((flag) => flag.enabled).length, [flags]);
  const disabledCount = flags.length - enabledCount;

  useEffect(() => {
    const normalizedAppName = appName.trim();
    if (!normalizedAppName) {
      setFlags([]);
      setLoading(false);
      setError("App name is required.");
      return;
    }

    void loadFlags(normalizedAppName, selectedEnvironment);
  }, [appName, selectedEnvironment]);

  useEffect(() => {
    window.localStorage.setItem("ff_theme", theme);
    document.body.classList.toggle("dark-mode", theme === "dark");
  }, [theme]);

  function loadFlags(
    targetAppName: string,
    environment: Environment,
    options: { showLoadingState?: boolean } = {},
  ): Promise<void> {
    const showLoadingState = options.showLoadingState ?? true;
    if (showLoadingState) {
      setLoading(true);
    }

    setError(null);

    return getFlags(targetAppName, environment)
      .then((result) => {
        setFlags(result.flags);
        setIsStale(result.stale);
        setCacheWarning(result.warning);
      })
      .catch((loadError) => {
        setError(extractErrorMessage(loadError, "Failed to load flags."));
        setIsStale(false);
        setCacheWarning(null);
      })
      .finally(() => {
        if (showLoadingState) {
          setLoading(false);
        }
        setIsEnvironmentSwitching(false);
      });
  }

  function handleCreate(): void {
    const key = keyInput.trim();
    if (!key) {
      return;
    }

    setCreating(true);
    setError(null);

    createFlag(appName.trim(), selectedEnvironment, { key, enabled: false })
      .then(() => {
        setKeyInput("");
        return loadFlags(appName.trim(), selectedEnvironment, { showLoadingState: false });
      })
      .catch((createError) => {
        setError(extractErrorMessage(createError, "Failed to create flag."));
      })
      .finally(() => {
        setCreating(false);
      });
  }

  function handleToggle(flag: Flag): void {
    setTogglingKey(flag.key);
    setError(null);

    toggleFlag(appName.trim(), selectedEnvironment, flag.key, !flag.enabled)
      .then(() => loadFlags(appName.trim(), selectedEnvironment, { showLoadingState: false }))
      .catch((toggleError) => {
        setError(extractErrorMessage(toggleError, "Failed to toggle flag."));
      })
      .finally(() => {
        setTogglingKey(null);
      });
  }

  function handleDelete(flag: Flag): void {
    const normalizedAppName = appName.trim();
    const confirmed = window.confirm(
      `Delete "${flag.key}" from ${normalizedAppName}/${selectedEnvironment}? This removes the key from consuming apps.`,
    );
    if (!confirmed) {
      return;
    }

    setDeletingKey(flag.key);
    setError(null);

    deleteFlag(normalizedAppName, selectedEnvironment, flag.key)
      .then(() => loadFlags(normalizedAppName, selectedEnvironment, { showLoadingState: false }))
      .catch((deleteError) => {
        setError(extractErrorMessage(deleteError, "Failed to delete flag."));
      })
      .finally(() => {
        setDeletingKey(null);
      });
  }

  function handleEnvironmentChange(environment: Environment) {
    setIsEnvironmentSwitching(true);
    setSelectedEnvironment(environment);
  }

  function handleAppNameChange(value: string) {
    setIsEnvironmentSwitching(true);
    setAppName(value);
  }

  function handleThemeToggle() {
    setTheme((current) => (current === "dark" ? "light" : "dark"));
  }

  return (
    <main className={theme === "dark" ? "dashboard dark" : "dashboard"}>
      <DashboardOrnaments />

      <TopBar
        theme={theme}
        appName={appName}
        selectedEnvironment={selectedEnvironment}
        onToggleTheme={handleThemeToggle}
        onAppNameChange={handleAppNameChange}
        onEnvironmentChange={handleEnvironmentChange}
      />

      <header className="hero">
        <p className="eyebrow">Feature Management</p>
        <h1>Flag Dashboard</h1>
        <p className="subtitle">Environment-aware controls for safe and gradual rollouts.</p>
      </header>

      {isStale ? (
        <p className="status warning">
          Showing cached data for <strong>{selectedEnvironment}</strong>.{" "}
          {cacheWarning ? `(${cacheWarning})` : "Latest backend read is temporarily unavailable."}
        </p>
      ) : null}

      {error ? <p className="status error">{error}</p> : null}
      {loading && !isEnvironmentSwitching ? <p className="status">Loading flags...</p> : null}

      <StatsGrid total={flags.length} enabled={enabledCount} disabled={disabledCount} />

      <ComposerSection
        appName={appName.trim() || "default"}
        selectedEnvironment={selectedEnvironment}
        keyInput={keyInput}
        creating={creating}
        onKeyInputChange={setKeyInput}
        onCreate={handleCreate}
      />

      <FlagsSection
        appName={appName.trim() || "default"}
        flags={flags}
        selectedEnvironment={selectedEnvironment}
        loading={loading}
        isEnvironmentSwitching={isEnvironmentSwitching}
        togglingKey={togglingKey}
        deletingKey={deletingKey}
        onToggle={handleToggle}
        onDelete={handleDelete}
      />
    </main>
  );
}

export default Dashboard;
