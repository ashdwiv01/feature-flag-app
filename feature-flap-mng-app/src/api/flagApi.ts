export type Flag = {
  id: number;
  key: string;
  environment: Environment;
  enabled: boolean;
  created_at: string;
  updated_at: string;
};

export type Environment = "prod" | "staging";

export type GetFlagsResult = {
  flags: Flag[];
  stale: boolean;
  warning: string | null;
};

const API_BASE_URL = (import.meta.env.VITE_API_BASE_URL ?? "").replace(/\/$/, "");
export const DEFAULT_APP_NAME = (import.meta.env.VITE_DEFAULT_APP_NAME ?? "famleys-ecom").trim();

function assertOk(res: Response): Promise<Response> {
  if (!res.ok) {
    return res.text().then((raw) => {
      const details = raw.trim();
      throw new Error(details || `Request failed: ${res.status} ${res.statusText}`);
    });
  }
  return Promise.resolve(res);
}

function getEnvironmentFlagsUrl(appName: string, environment: Environment): string {
  return `${API_BASE_URL}/apps/${encodeURIComponent(appName)}/environments/${encodeURIComponent(environment)}/flags`;
}

export function getFlags(appName: string, environment: Environment): Promise<GetFlagsResult> {
  return fetch(getEnvironmentFlagsUrl(appName, environment))
    .then(assertOk)
    .then((res) =>
      res.json().then((flags) => ({
        flags: flags as Flag[],
        stale: res.headers.get("X-Data-Source") === "stale-cache",
        warning: res.headers.get("Warning"),
      })),
    );
}

export function createFlag(
  appName: string,
  environment: Environment,
  data: { key: string; enabled: boolean },
): Promise<void> {
  return fetch(getEnvironmentFlagsUrl(appName, environment), {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(data),
  })
    .then(assertOk)
    .then(() => undefined);
}

export function toggleFlag(
  appName: string,
  environment: Environment,
  key: string,
  enabled: boolean,
): Promise<void> {
  return fetch(`${getEnvironmentFlagsUrl(appName, environment)}/${encodeURIComponent(key)}`, {
    method: "PUT",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ enabled }),
  })
    .then(assertOk)
    .then(() => undefined);
}

export function deleteFlag(
  appName: string,
  environment: Environment,
  key: string,
): Promise<void> {
  return fetch(`${getEnvironmentFlagsUrl(appName, environment)}/${encodeURIComponent(key)}`, {
    method: "DELETE",
  })
    .then(assertOk)
    .then(() => undefined);
}
