import { describe, expect, it } from "vitest";

import {
  defaultOtaSettings,
  emptyOtaStatus,
  formatOtaBytes,
  otaBusy,
  otaProgress,
  parseOtaStatus,
} from "./ota-model";

describe("ota-model", () => {
  it("fills defaults for an empty snapshot", () => {
    const snap = parseOtaStatus({});
    expect(snap.phase).toBe("idle");
    expect(snap.configured).toBe(false);
    expect(snap.settings).toEqual(defaultOtaSettings());
    expect(snap.release).toBeNull();
    expect(snap.last_report).toBeNull();
    expect(() => parseOtaStatus(null)).toThrow("invalid OTA status");
    expect(() => parseOtaStatus("x")).toThrow("invalid OTA status");
  });

  it("keeps a valid snapshot intact", () => {
    const raw = {
      ...emptyOtaStatus(),
      revision: 7,
      configured: true,
      phase: "available",
      current_version: "1.0.3",
      settings: {
        ...defaultOtaSettings(),
        server_url: "https://ota.example.com",
      },
      release: {
        version: "1.0.4",
        date: "2026-12-26",
        display_name: "MAR",
        driver_group_id: "software-components",
        package_type: "app",
        package_identity: "a".repeat(64),
        installation_method: "exe",
        entry_file: "mar-setup.exe",
        command_args: "/S",
        file_url: "https://ota.example.com/f",
        file_size: 2048,
        check_sum: "b".repeat(64),
        system_model: "*",
        system_sku: "*",
        base_board_product: "*",
      },
      total_bytes: 2048,
      downloaded_bytes: 1024,
    };
    const snap = parseOtaStatus(raw);
    expect(snap.revision).toBe(7);
    expect(snap.settings.server_url).toBe("https://ota.example.com");
    expect(snap.release?.version).toBe("1.0.4");
    expect(snap.release?.command_args).toBe("/S");
    expect(otaProgress(snap)).toBe(50);
    expect(otaBusy(snap)).toBe(false);
    expect(otaBusy({ ...snap, phase: "installing" })).toBe(true);
  });

  it("normalizes unknown phases and drops releases without a version", () => {
    expect(parseOtaStatus({ phase: "exploded" }).phase).toBe("idle");
    expect(
      parseOtaStatus({ release: { date: "2026-12-26" } }).release,
    ).toBeNull();
    expect(otaProgress(emptyOtaStatus())).toBeNull();
  });

  it("formats byte sizes", () => {
    expect(formatOtaBytes(0)).toBe("0 B");
    expect(formatOtaBytes(512)).toBe("512 B");
    expect(formatOtaBytes(2048)).toBe("2.0 KiB");
    expect(formatOtaBytes(5 * 1024 * 1024)).toBe("5.0 MiB");
    expect(formatOtaBytes(118 * 1024 * 1024)).toBe("118 MiB");
  });
});
