import { OTA } from "../mygo";
import type { CommandTable } from "./types";

// Commands bound in commands_ota.go: the standalone MAR OTA module.
export const otaCommands = {
  ota_status: () => OTA.status(),
  ota_check: () => OTA.check(),
  ota_download: () => OTA.download(),
  ota_install: () => OTA.install(),
  ota_report: () => OTA.report(),
  ota_heartbeat: () => OTA.heartbeat(),
  ota_save_settings: (a: { input: unknown }) => OTA.saveSettings(a.input),
} satisfies CommandTable;
