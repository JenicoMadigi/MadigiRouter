import { invoke, isDesktopHost } from "../native-host/core";
import { listen } from "../native-host/event";
import {
  emptyOtaStatus,
  parseOtaStatus,
  type OtaSettingsPatch,
  type OtaStatus,
} from "./ota-model";

// The OTA bridge talks to the Go service bound in commands_ota.go. Without a
// desktop host (or when a test mocks native-host/core without invoke) it
// falls back to an unconfigured snapshot, so pages render in the browser.
function desktopAvailable(): boolean {
  try {
    // A page test may mock native-host/core with isDesktopHost only; reading
    // the missing binding throws inside the mock.
    return isDesktopHost() && typeof invoke === "function";
  } catch {
    return false;
  }
}

async function call(
  command: string,
  args?: Record<string, unknown>,
): Promise<OtaStatus> {
  return parseOtaStatus(await invoke(command, args));
}

export const getOtaStatus = (): Promise<OtaStatus> =>
  desktopAvailable() ? call("ota_status") : Promise.resolve(emptyOtaStatus());

export const checkOta = () => call("ota_check");
export const downloadOta = () => call("ota_download");
export const installOta = () => call("ota_install");
export const retryOtaReport = () => call("ota_report");
export const sendOtaHeartbeat = () => call("ota_heartbeat");
export const saveOtaSettings = (patch: OtaSettingsPatch) =>
  call("ota_save_settings", { input: patch });

export const listenOtaUpdates = (
  listener: (status: OtaStatus) => void,
): Promise<() => void> => {
  if (!desktopAvailable()) return Promise.resolve(() => {});
  return listen<unknown>("ota-status", ({ payload }) => {
    try {
      listener(parseOtaStatus(payload));
    } catch (error) {
      console.error("Invalid OTA status event", error);
    }
  });
};
