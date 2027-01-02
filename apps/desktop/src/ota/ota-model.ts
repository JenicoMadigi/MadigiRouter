// Model of the standalone MAR OTA module. Field names follow the JSON the
// Go side (ota/client OTAStatus) emits; nothing here depends on the AstrLink
// core or on the MyGo app updater in update-model.ts.

export const OTA_PHASES = [
  "idle",
  "unconfigured",
  "checking",
  "up_to_date",
  "available",
  "downloading",
  "ready",
  "installing",
  "installed",
  "error",
] as const;
export type OtaPhase = (typeof OTA_PHASES)[number];

export interface OtaSettings {
  server_url: string;
  app_id: string;
  api_key_set: boolean;
  api_key_hint: string;
  auto_check: boolean;
  auto_download: boolean;
  auto_install: boolean;
  source: string;
  github_repo: string;
  language: string;
  env: string;
  share_serial: boolean;
}

export interface OtaIdentity {
  system_manufacturer: string;
  system_model: string;
  system_sku: string;
  base_board_product: string;
  serial_number_set: boolean;
}

/** The catalog package offered to this installation. */
export interface OtaRelease {
  version: string;
  date: string;
  display_name: string;
  driver_group_id: string;
  package_type: string;
  package_identity: string;
  installation_method: string;
  entry_file: string;
  command_args: string;
  file_url: string;
  file_size: number;
  check_sum: string;
  system_model: string;
  system_sku: string;
  base_board_product: string;
}

export interface OtaReport {
  at: string;
  version: string;
  result: boolean;
  description: string;
  delivered: boolean;
}

export interface OtaStatus {
  revision: number;
  app_name: string;
  current_version: string;
  platform: string;
  arch: string;
  install_supported: boolean;
  configured: boolean;
  settings: OtaSettings;
  identity: OtaIdentity;
  phase: OtaPhase;
  release: OtaRelease | null;
  downloaded_bytes: number;
  total_bytes: number;
  last_checked_at: string | null;
  server_time_skew_seconds: number | null;
  last_heartbeat_at: string | null;
  last_report: OtaReport | null;
  error_code: string;
  error_detail: string;
  updated_at: string;
}

/** The patch the OTA panel saves; absent fields keep their value. */
export interface OtaSettingsPatch {
  server_url?: string;
  app_id?: string;
  api_key?: string;
  clear_api_key?: boolean;
  auto_check?: boolean;
  auto_download?: boolean;
  auto_install?: boolean;
  source?: string;
  github_repo?: string;
  language?: string;
  env?: string;
  share_serial?: boolean;
}

export const defaultOtaSettings = (): OtaSettings => ({
  server_url: "",
  app_id: "",
  api_key_set: false,
  api_key_hint: "",
  auto_check: true,
  auto_download: true,
  auto_install: false,
  source: "server",
  github_repo: "",
  language: "zh-CN",
  env: "PROD",
  share_serial: false,
});

export const emptyOtaStatus = (): OtaStatus => ({
  revision: 0,
  app_name: "MAR",
  current_version: "",
  platform: "browser",
  arch: "",
  install_supported: false,
  configured: false,
  settings: defaultOtaSettings(),
  identity: {
    system_manufacturer: "",
    system_model: "",
    system_sku: "",
    base_board_product: "",
    serial_number_set: false,
  },
  phase: "unconfigured",
  release: null,
  downloaded_bytes: 0,
  total_bytes: 0,
  last_checked_at: null,
  server_time_skew_seconds: null,
  last_heartbeat_at: null,
  last_report: null,
  error_code: "",
  error_detail: "",
  updated_at: "",
});

function record(value: unknown): Record<string, unknown> | null {
  return value && typeof value === "object" && !Array.isArray(value)
    ? (value as Record<string, unknown>)
    : null;
}

function text(value: unknown, fallback = ""): string {
  return typeof value === "string" ? value : fallback;
}

function integer(value: unknown, fallback = 0): number {
  return typeof value === "number" && Number.isFinite(value) ? value : fallback;
}

function flag(value: unknown, fallback = false): boolean {
  return typeof value === "boolean" ? value : fallback;
}

function nullableText(value: unknown): string | null {
  return typeof value === "string" ? value : null;
}

function nullableNumber(value: unknown): number | null {
  return typeof value === "number" && Number.isFinite(value) ? value : null;
}

function parseSettings(value: unknown): OtaSettings {
  const raw = record(value);
  const base = defaultOtaSettings();
  if (!raw) return base;
  return {
    server_url: text(raw.server_url, base.server_url),
    app_id: text(raw.app_id, base.app_id),
    api_key_set: flag(raw.api_key_set),
    api_key_hint: text(raw.api_key_hint),
    auto_check: flag(raw.auto_check, base.auto_check),
    auto_download: flag(raw.auto_download, base.auto_download),
    auto_install: flag(raw.auto_install, base.auto_install),
    source: text(raw.source, base.source) || base.source,
    github_repo: text(raw.github_repo, base.github_repo),
    language: text(raw.language, base.language),
    env: text(raw.env, base.env),
    share_serial: flag(raw.share_serial),
  };
}

function parseIdentity(value: unknown): OtaIdentity {
  const raw = record(value) ?? {};
  return {
    system_manufacturer: text(raw.system_manufacturer),
    system_model: text(raw.system_model),
    system_sku: text(raw.system_sku),
    base_board_product: text(raw.base_board_product),
    serial_number_set: flag(raw.serial_number_set),
  };
}

function parseRelease(value: unknown): OtaRelease | null {
  const raw = record(value);
  if (!raw) return null;
  const version = text(raw.version);
  if (!version) return null;
  return {
    version,
    date: text(raw.date),
    display_name: text(raw.display_name),
    driver_group_id: text(raw.driver_group_id),
    package_type: text(raw.package_type),
    package_identity: text(raw.package_identity),
    installation_method: text(raw.installation_method),
    entry_file: text(raw.entry_file),
    command_args: text(raw.command_args),
    file_url: text(raw.file_url),
    file_size: integer(raw.file_size),
    check_sum: text(raw.check_sum),
    system_model: text(raw.system_model),
    system_sku: text(raw.system_sku),
    base_board_product: text(raw.base_board_product),
  };
}

function parseReport(value: unknown): OtaReport | null {
  const raw = record(value);
  if (!raw) return null;
  return {
    at: text(raw.at),
    version: text(raw.version),
    result: flag(raw.result),
    description: text(raw.description),
    delivered: flag(raw.delivered),
  };
}

/** parseOtaStatus validates the snapshot the host sends and fills defaults. */
export function parseOtaStatus(value: unknown): OtaStatus {
  const raw = record(value);
  if (!raw) throw new Error("invalid OTA status");
  const phase = text(raw.phase, "idle");
  const known = (OTA_PHASES as readonly string[]).includes(phase);
  return {
    revision: integer(raw.revision),
    app_name: text(raw.app_name, "MAR"),
    current_version: text(raw.current_version),
    platform: text(raw.platform),
    arch: text(raw.arch),
    install_supported: flag(raw.install_supported),
    configured: flag(raw.configured),
    settings: parseSettings(raw.settings),
    identity: parseIdentity(raw.identity),
    phase: (known ? phase : "idle") as OtaPhase,
    release: parseRelease(raw.release),
    downloaded_bytes: integer(raw.downloaded_bytes),
    total_bytes: integer(raw.total_bytes),
    last_checked_at: nullableText(raw.last_checked_at),
    server_time_skew_seconds: nullableNumber(raw.server_time_skew_seconds),
    last_heartbeat_at: nullableText(raw.last_heartbeat_at),
    last_report: parseReport(raw.last_report),
    error_code: text(raw.error_code),
    error_detail: text(raw.error_detail),
    updated_at: text(raw.updated_at),
  };
}

/** formatOtaBytes renders a byte count with binary units. */
export function formatOtaBytes(bytes: number): string {
  if (!Number.isFinite(bytes) || bytes <= 0) return "0 B";
  const units = ["B", "KiB", "MiB", "GiB"];
  let value = bytes;
  let unit = 0;
  while (value >= 1024 && unit < units.length - 1) {
    value /= 1024;
    unit += 1;
  }
  return `${value >= 100 || unit === 0 ? Math.round(value) : value.toFixed(1)} ${units[unit]}`;
}

/** otaProgress is the download percentage, or null when unknown. */
export function otaProgress(status: OtaStatus): number | null {
  const total = status.total_bytes;
  if (total <= 0) return null;
  const ratio = status.downloaded_bytes / total;
  return Math.max(0, Math.min(100, Math.round(ratio * 100)));
}

/** otaCanCheck reports whether a manual check can start now. */
export function otaBusy(status: OtaStatus): boolean {
  return (
    status.phase === "checking" ||
    status.phase === "downloading" ||
    status.phase === "installing"
  );
}
