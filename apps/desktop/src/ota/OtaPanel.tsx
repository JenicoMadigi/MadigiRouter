import { useCallback, useEffect, useRef, useState } from "react";

import { ConfirmDialog } from "@/components/ConfirmDialog";
import { Panel, PanelHeader } from "@/components/Panel";
import { ArrowDown, RefreshCw } from "@/components/icons";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Progress } from "@/components/ui/progress";
import { Switch } from "@/components/ui/switch";
import { cn } from "@/lib/utils";
import { useLocale, useT } from "../i18n";
import {
  checkOta,
  downloadOta,
  getOtaStatus,
  installOta,
  listenOtaUpdates,
  retryOtaReport,
  saveOtaSettings,
  sendOtaHeartbeat,
} from "./ota-bridge";
import {
  defaultOtaSettings,
  emptyOtaStatus,
  formatOtaBytes,
  otaBusy,
  otaProgress,
  type OtaPhase,
  type OtaSettings,
  type OtaSettingsPatch,
  type OtaStatus,
} from "./ota-model";

const PHASE_BADGE: Record<
  OtaPhase,
  "default" | "secondary" | "accent" | "destructive" | "outline"
> = {
  idle: "outline",
  unconfigured: "outline",
  checking: "accent",
  up_to_date: "secondary",
  available: "default",
  downloading: "accent",
  ready: "default",
  installing: "accent",
  installed: "default",
  error: "destructive",
};

const ERROR_CODES: readonly string[] = [
  "network",
  "timeout",
  "unauthorized",
  "bad_request",
  "server",
  "invalid_package",
  "checksum",
  "size",
  "prepare",
  "install_failed",
  "manual",
  "unsupported",
  "interrupted",
  "internal",
];

interface Draft {
  server_url: string;
  app_id: string;
  api_key: string;
  auto_check: boolean;
  auto_download: boolean;
  auto_install: boolean;
  source: string;
  github_repo: string;
  language: string;
  share_serial: boolean;
  clear_api_key: boolean;
}

function draftOf(settings: OtaSettings): Draft {
  return {
    server_url: settings.server_url,
    app_id: settings.app_id,
    api_key: "",
    auto_check: settings.auto_check,
    auto_download: settings.auto_download,
    auto_install: settings.auto_install,
    source: settings.source || "server",
    github_repo: settings.github_repo,
    language: settings.language,
    share_serial: settings.share_serial,
    clear_api_key: false,
  };
}

function formatTime(value: string, locale: string): string {
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return value;
  try {
    return date.toLocaleString(locale, {
      month: "short",
      day: "numeric",
      hour: "2-digit",
      minute: "2-digit",
    });
  } catch {
    return date.toISOString();
  }
}

/**
 * OtaPanel is the UI of the standalone OTA module: it renders the state of
 * the OTA service (catalog check, verified download, installer run and the
 * upgrade report) and edits its settings. Independent of About's MyGo
 * updater.
 */
export function OtaPanel() {
  const t = useT();
  const locale = useLocale();
  const [status, setStatus] = useState<OtaStatus>(emptyOtaStatus);
  const [busy, setBusy] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [settingsOpen, setSettingsOpen] = useState(false);
  const [draft, setDraft] = useState<Draft>(() =>
    draftOf(defaultOtaSettings()),
  );
  const [saved, setSaved] = useState(false);
  const [confirmInstall, setConfirmInstall] = useState(false);
  const alive = useRef(true);

  const accept = useCallback((next: OtaStatus) => {
    setStatus((current) =>
      next.revision >= current.revision ? next : current,
    );
  }, []);

  useEffect(() => {
    alive.current = true;
    let cancelled = false;
    let stop: (() => void) | undefined;
    void listenOtaUpdates((next) => {
      if (!cancelled) accept(next);
    })
      .then(async (unlisten) => {
        if (cancelled) {
          unlisten();
          return;
        }
        stop = unlisten;
        const next = await getOtaStatus();
        if (!cancelled) accept(next);
      })
      .catch((err) => {
        if (!cancelled) setError(String(err));
      });
    return () => {
      cancelled = true;
      alive.current = false;
      stop?.();
    };
  }, [accept]);

  async function run(action: () => Promise<OtaStatus>, label: string) {
    setBusy(label);
    setError(null);
    try {
      const next = await action();
      if (alive.current) accept(next);
    } catch (err) {
      if (alive.current) {
        setError(err instanceof Error ? err.message : String(err));
      }
    } finally {
      if (alive.current) setBusy(null);
    }
  }

  function toggleSettings() {
    setDraft(draftOf(status.settings));
    setSaved(false);
    setSettingsOpen((open) => !open);
  }

  function save() {
    const patch: OtaSettingsPatch = {
      server_url: draft.server_url.trim(),
      app_id: draft.app_id.trim(),
      auto_check: draft.auto_check,
      auto_download: draft.auto_download,
      auto_install: draft.auto_install,
      source: draft.source,
      github_repo: draft.github_repo.trim(),
      language: draft.language,
      share_serial: draft.share_serial,
    };
    if (draft.api_key.trim()) patch.api_key = draft.api_key.trim();
    if (draft.clear_api_key) patch.clear_api_key = true;
    void run(async () => {
      const next = await saveOtaSettings(patch);
      setDraft(draftOf(next.settings));
      setSaved(true);
      return next;
    }, "save");
  }

  const working = busy !== null || otaBusy(status);
  const release = status.release;
  const progress = otaProgress(status);
  const canCheck = status.configured && !working;
  const errorKey =
    status.error_code && ERROR_CODES.includes(status.error_code)
      ? `ota.error.${status.error_code}`
      : null;
  const showProgress =
    progress !== null &&
    (status.phase === "downloading" ||
      status.phase === "ready" ||
      status.phase === "installing");
  const phaseLabel = t(`ota.phase.${status.phase}`);

  return (
    <>
      <Panel data-slot="ota-panel">
        <PanelHeader
          className="flex-wrap items-center gap-3 px-5 py-4"
          actions={
            <div className="flex items-center gap-2">
              <Button
                variant="ghost"
                size="sm"
                aria-expanded={settingsOpen}
                disabled={busy !== null}
                onClick={toggleSettings}
              >
                {t("ota.settings")}
              </Button>
              <Button
                variant="default"
                size="sm"
                disabled={!canCheck}
                onClick={() => void run(checkOta, "check")}
              >
                <RefreshCw
                  aria-hidden="true"
                  className={cn(
                    status.phase === "checking" && "motion-safe:animate-spin",
                  )}
                />
                {t("ota.check")}
              </Button>
            </div>
          }
        >
          <div className="flex flex-wrap items-center gap-2">
            <h2 className="text-base font-semibold">{t("ota.title")}</h2>
            <Badge variant={PHASE_BADGE[status.phase]} data-slot="ota-phase">
              {phaseLabel}
            </Badge>
            {status.current_version ? (
              <span className="text-xs text-muted-foreground">
                {t("ota.currentVersion", { version: status.current_version })}
              </span>
            ) : null}
          </div>
          <p className="mt-1 text-xs text-muted-foreground">
            {t("ota.subtitle")}
          </p>
        </PanelHeader>

        <div className="flex flex-col gap-3 px-5 py-4 text-sm">
          {!status.configured ? (
            <p className="text-xs text-muted-foreground">
              {t("ota.unconfigured")}
            </p>
          ) : (
            <p className="text-xs text-muted-foreground" data-slot="ota-source">
              {status.settings.source === "github"
                ? t("ota.sourceGithubLine", {
                    repo: status.settings.github_repo,
                  })
                : t("ota.sourceServerLine", {
                    url: status.settings.server_url,
                  })}
            </p>
          )}

          {release ? (
            <div className="flex flex-col gap-1" data-slot="ota-release">
              <div className="flex flex-wrap items-baseline gap-x-2">
                <span className="font-medium">
                  {t("ota.version", { version: release.version })}
                </span>
                {release.date ? (
                  <span className="text-xs text-muted-foreground">
                    {release.date}
                  </span>
                ) : null}
                {release.display_name ? (
                  <span className="text-xs text-muted-foreground">
                    {release.display_name}
                  </span>
                ) : null}
              </div>
              <div className="text-xs text-muted-foreground">
                {t("ota.releaseMeta", {
                  size: formatOtaBytes(release.file_size),
                  method: release.installation_method,
                  entry: release.entry_file || "—",
                })}
              </div>
            </div>
          ) : null}

          {showProgress && progress !== null ? (
            <div className="flex items-center gap-3">
              <Progress
                value={progress}
                aria-label={t("ota.progressLabel")}
                tone={status.phase === "ready" ? "success" : "default"}
                className="flex-1"
              />
              <span className="text-right font-mono text-xs tabular-nums text-muted-foreground">
                {formatOtaBytes(status.downloaded_bytes)} /{" "}
                {formatOtaBytes(status.total_bytes)}
              </span>
            </div>
          ) : null}

          {status.phase === "error" ? (
            <div role="alert" className="text-xs text-destructive">
              {errorKey ? t(errorKey) : status.error_code}
              {status.error_detail ? ` · ${status.error_detail}` : ""}
            </div>
          ) : null}

          <div className="flex flex-wrap items-center gap-2">
            {status.phase === "available" ? (
              <Button
                size="sm"
                disabled={working}
                onClick={() => void run(downloadOta, "download")}
              >
                <ArrowDown aria-hidden="true" />
                {t("ota.download")}
              </Button>
            ) : null}
            {status.phase === "ready" ? (
              <Button
                size="sm"
                disabled={working || !status.install_supported}
                onClick={() => setConfirmInstall(true)}
              >
                {t("ota.install")}
              </Button>
            ) : null}
            {status.last_report && !status.last_report.delivered ? (
              <Button
                variant="outline"
                size="sm"
                disabled={working}
                onClick={() => void run(retryOtaReport, "report")}
              >
                {t("ota.retryReport")}
              </Button>
            ) : null}
            {working ? (
              <span className="text-xs text-muted-foreground" role="status">
                {status.phase === "downloading" || busy === "download"
                  ? t("ota.downloading", {
                      percent: progress ?? 0,
                    })
                  : status.phase === "installing" || busy === "install"
                    ? t("ota.installing")
                    : t("ota.checking")}
              </span>
            ) : null}
          </div>

          {status.last_checked_at || status.last_report ? (
            <div className="flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-muted-foreground">
              {status.last_checked_at ? (
                <span>
                  {t("ota.lastChecked", {
                    time: formatTime(status.last_checked_at, locale),
                  })}
                </span>
              ) : null}
              {status.last_report ? (
                <span>
                  {t("ota.lastReport", {
                    version: status.last_report.version,
                    result: status.last_report.result
                      ? t("ota.reportOk")
                      : t("ota.reportFailed"),
                    state: status.last_report.delivered
                      ? t("ota.reportDelivered")
                      : t("ota.reportQueued"),
                  })}
                </span>
              ) : null}
              {status.last_heartbeat_at ? (
                <Button
                  variant="link"
                  size="xs"
                  className="h-auto p-0 text-xs font-normal text-muted-foreground"
                  disabled={working || !status.configured}
                  onClick={() => void run(sendOtaHeartbeat, "heartbeat")}
                >
                  {t("ota.heartbeat")}
                </Button>
              ) : null}
            </div>
          ) : null}

          {error ? (
            <div role="alert" className="text-xs text-destructive">
              {error}
            </div>
          ) : null}

          {settingsOpen ? (
            <div
              className="flex flex-col gap-3 border-t pt-3"
              data-slot="ota-settings"
            >
              <div className="grid gap-1.5">
                <Label className="text-xs">{t("ota.source")}</Label>
                <div
                  className="flex flex-wrap gap-2"
                  role="group"
                  aria-label={t("ota.source")}
                >
                  <Button
                    type="button"
                    size="sm"
                    variant={draft.source === "github" ? "default" : "outline"}
                    aria-pressed={draft.source === "github"}
                    data-testid="ota-source-github"
                    disabled={busy !== null}
                    onClick={() => setDraft({ ...draft, source: "github" })}
                  >
                    {t("ota.sourceGithub")}
                  </Button>
                  <Button
                    type="button"
                    size="sm"
                    variant={draft.source === "server" ? "default" : "outline"}
                    aria-pressed={draft.source === "server"}
                    data-testid="ota-source-server"
                    disabled={busy !== null}
                    onClick={() => setDraft({ ...draft, source: "server" })}
                  >
                    {t("ota.sourceServer")}
                  </Button>
                </div>
              </div>
              {draft.source === "github" ? (
                <div className="grid gap-1.5">
                  <Label htmlFor="ota-github-repo" className="text-xs">
                    {t("ota.githubRepo")}
                  </Label>
                  <Input
                    id="ota-github-repo"
                    value={draft.github_repo}
                    placeholder="JenicoMadigi/MadigiRouter"
                    autoComplete="off"
                    spellCheck={false}
                    disabled={busy !== null}
                    onChange={(event) =>
                      setDraft({ ...draft, github_repo: event.target.value })
                    }
                  />
                </div>
              ) : (
                <>
                  <div className="grid gap-1.5">
                    <Label htmlFor="ota-server-url" className="text-xs">
                      {t("ota.serverUrl")}
                    </Label>
                    <Input
                      id="ota-server-url"
                      value={draft.server_url}
                      placeholder="https://ota.example.com"
                      autoComplete="off"
                      spellCheck={false}
                      disabled={busy !== null}
                      onChange={(event) =>
                        setDraft({ ...draft, server_url: event.target.value })
                      }
                    />
                  </div>
                  <div className="grid gap-3 sm:grid-cols-2">
                    <div className="grid gap-1.5">
                      <Label htmlFor="ota-app-id" className="text-xs">
                        {t("ota.appId")}
                      </Label>
                      <Input
                        id="ota-app-id"
                        value={draft.app_id}
                        placeholder="MAR"
                        autoComplete="off"
                        spellCheck={false}
                        disabled={busy !== null}
                        onChange={(event) =>
                          setDraft({ ...draft, app_id: event.target.value })
                        }
                      />
                    </div>
                    <div className="grid gap-1.5">
                      <Label htmlFor="ota-api-key" className="text-xs">
                        {t("ota.apiKey")}
                      </Label>
                      <Input
                        id="ota-api-key"
                        type="password"
                        autoComplete="off"
                        value={draft.api_key}
                        disabled={busy !== null}
                        placeholder={
                          status.settings.api_key_set
                            ? t("ota.apiKeySet", {
                                hint: status.settings.api_key_hint,
                              })
                            : t("ota.apiKeyPlaceholder")
                        }
                        onChange={(event) =>
                          setDraft({ ...draft, api_key: event.target.value })
                        }
                      />
                    </div>
                  </div>
                </>
              )}
              <div className="flex flex-wrap gap-x-6 gap-y-2">
                <label className="flex items-center gap-2 text-xs">
                  <Switch
                    id="ota-auto-check"
                    checked={draft.auto_check}
                    disabled={busy !== null}
                    onCheckedChange={(value) =>
                      setDraft({ ...draft, auto_check: value })
                    }
                  />
                  <span>{t("ota.autoCheck")}</span>
                </label>
                <label className="flex items-center gap-2 text-xs">
                  <Switch
                    id="ota-auto-download"
                    checked={draft.auto_download}
                    disabled={busy !== null}
                    onCheckedChange={(value) =>
                      setDraft({ ...draft, auto_download: value })
                    }
                  />
                  <span>{t("ota.autoDownload")}</span>
                </label>
                <label className="flex items-center gap-2 text-xs">
                  <Switch
                    id="ota-auto-install"
                    checked={draft.auto_install}
                    disabled={busy !== null}
                    onCheckedChange={(value) =>
                      setDraft({ ...draft, auto_install: value })
                    }
                  />
                  <span>{t("ota.autoInstall")}</span>
                </label>
                <label className="flex items-center gap-2 text-xs">
                  <Switch
                    id="ota-share-serial"
                    checked={draft.share_serial}
                    disabled={busy !== null}
                    onCheckedChange={(value) =>
                      setDraft({ ...draft, share_serial: value })
                    }
                  />
                  <span>{t("ota.shareSerial")}</span>
                </label>
              </div>
              {status.settings.api_key_set ? (
                <label className="flex items-center gap-2 text-xs">
                  <Switch
                    id="ota-clear-key"
                    checked={draft.clear_api_key}
                    disabled={busy !== null}
                    onCheckedChange={(value) =>
                      setDraft({ ...draft, clear_api_key: value })
                    }
                  />
                  <span>{t("ota.clearApiKey")}</span>
                </label>
              ) : null}
              <div className="flex flex-wrap items-center gap-2">
                <Button size="sm" disabled={busy !== null} onClick={save}>
                  {t("ota.save")}
                </Button>
                {saved ? (
                  <span className="text-xs text-muted-foreground" role="status">
                    {t("ota.saved")}
                  </span>
                ) : null}
                <span className="ml-auto text-xs text-muted-foreground">
                  {t("ota.identity", {
                    manufacturer: status.identity.system_manufacturer || "—",
                    model: status.identity.system_model || "—",
                  })}
                </span>
              </div>
            </div>
          ) : null}
        </div>
      </Panel>

      <ConfirmDialog
        open={confirmInstall}
        title={t("ota.confirmTitle", { version: release?.version ?? "" })}
        description={t("ota.confirmDescription", {
          version: release?.version ?? "",
        })}
        confirmLabel={t("ota.confirmInstall")}
        onCancel={() => setConfirmInstall(false)}
        onConfirm={() => {
          setConfirmInstall(false);
          void run(installOta, "install");
        }}
      />
    </>
  );
}
