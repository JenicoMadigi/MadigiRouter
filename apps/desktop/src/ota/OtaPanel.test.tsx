// @vitest-environment happy-dom
import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

const mocks = vi.hoisted(() => ({
  getOtaStatus: vi.fn(),
  listenOtaUpdates: vi.fn(),
  checkOta: vi.fn(),
  downloadOta: vi.fn(),
  installOta: vi.fn(),
  retryOtaReport: vi.fn(),
  saveOtaSettings: vi.fn(),
  sendOtaHeartbeat: vi.fn(),
}));
vi.mock("./ota-bridge", () => mocks);

import { applyLocale } from "../i18n";
import { OtaPanel } from "./OtaPanel";
import {
  defaultOtaSettings,
  emptyOtaStatus,
  type OtaStatus,
} from "./ota-model";

const snapshot = (patch: Partial<OtaStatus> = {}): OtaStatus => ({
  ...emptyOtaStatus(),
  current_version: "1.0.3",
  ...patch,
});

const configured = (patch: Partial<OtaStatus> = {}) =>
  snapshot({
    configured: true,
    phase: "up_to_date",
    install_supported: true,
    settings: {
      ...defaultOtaSettings(),
      server_url: "https://ota.example.com",
      app_id: "MAR",
      api_key_set: true,
      api_key_hint: "6789",
    },
    ...patch,
  });

const release = {
  version: "1.0.4",
  date: "2026-12-26",
  display_name: "MAR",
  driver_group_id: "software-components",
  package_type: "app",
  package_identity: "a".repeat(64),
  installation_method: "exe",
  entry_file: "mar-setup-1.0.4-amd64.exe",
  command_args: "/S",
  file_url: "https://ota.example.com/download",
  file_size: 2048,
  check_sum: "b".repeat(64),
  system_model: "*",
  system_sku: "*",
  base_board_product: "*",
};

describe("OtaPanel", () => {
  let container: HTMLDivElement, root: Root;
  let emit: ((status: OtaStatus) => void) | undefined;

  beforeEach(async () => {
    vi.clearAllMocks();
    emit = undefined;
    mocks.listenOtaUpdates.mockImplementation(
      async (listener: (status: OtaStatus) => void) => {
        emit = listener;
        return () => {};
      },
    );
    mocks.getOtaStatus.mockResolvedValue(configured());
    container = document.createElement("div");
    document.body.append(container);
    root = createRoot(container);
    await applyLocale("en");
  });

  afterEach(async () => {
    await act(async () => root.unmount());
    container.remove();
  });

  async function render(status: OtaStatus = configured()) {
    mocks.getOtaStatus.mockResolvedValue(status);
    await act(async () => root.render(<OtaPanel />));
  }

  function button(label: string) {
    return Array.from(container.querySelectorAll("button")).find(
      (b) => b.textContent?.trim() === label,
    );
  }

  function input(id: string) {
    return container.querySelector<HTMLInputElement>(`#${id}`)!;
  }

  async function type(id: string, value: string) {
    const el = input(id);
    const setter = Object.getOwnPropertyDescriptor(
      HTMLInputElement.prototype,
      "value",
    )!.set!;
    await act(async () => {
      setter.call(el, value);
      el.dispatchEvent(new Event("input", { bubbles: true }));
    });
  }

  it("shows the phase and checks the catalog", async () => {
    mocks.checkOta.mockResolvedValue(
      configured({ revision: 2, phase: "available", release }),
    );
    await render();
    expect(container.textContent).toContain("OTA updates");
    expect(container.textContent).toContain("Up to date");
    expect(container.textContent).toContain("Current 1.0.3");
    await act(async () => {
      button("Check")!.click();
    });
    expect(mocks.checkOta).toHaveBeenCalledTimes(1);
    expect(container.textContent).toContain("Update available");
    expect(container.textContent).toContain("Version 1.0.4");
    expect(container.textContent).toContain("2.0 KiB");
  });

  it("disables the check until an OTA service is configured", async () => {
    await render(snapshot({ phase: "unconfigured" }));
    expect(container.textContent).toContain("Not configured");
    expect(container.textContent).toContain("Set the OTA service URL");
    expect(button("Check")!.disabled).toBe(true);
    expect(
      container.querySelector('[data-slot="ota-phase"]')?.textContent,
    ).toBe("Not configured");
  });

  it("saves settings and only sends a new API key when typed", async () => {
    const saved = configured({
      revision: 2,
      settings: {
        ...defaultOtaSettings(),
        server_url: "https://ota.new.example.com",
        app_id: "MAR",
        api_key_set: true,
        api_key_hint: "9999",
        auto_download: false,
      },
    });
    mocks.saveOtaSettings.mockResolvedValue(saved);
    await render();
    await act(async () => {
      button("Settings")!.click();
    });
    await type("ota-server-url", "https://ota.new.example.com");
    await type("ota-api-key", "fresh-key-9999");
    const autoDownload =
      container.querySelector<HTMLButtonElement>("#ota-auto-download")!;
    await act(async () => autoDownload.click());
    await act(async () => {
      button("Save")!.click();
    });
    expect(mocks.saveOtaSettings).toHaveBeenCalledWith({
      server_url: "https://ota.new.example.com",
      app_id: "MAR",
      auto_check: true,
      auto_download: false,
      auto_install: false,
      source: "server",
      github_repo: "",
      language: "zh-CN",
      share_serial: false,
      api_key: "fresh-key-9999",
    });
    expect(container.textContent).toContain("Saved");
    // The typed key is not kept in the form; the hint now shows the new key.
    expect(input("ota-api-key").value).toBe("");
    expect(input("ota-api-key").placeholder).toContain("9999");
  });

  it("shows the GitHub Releases source and saves its repository", async () => {
    const github = configured({
      settings: {
        ...defaultOtaSettings(),
        source: "github",
        github_repo: "JenicoMadigi/MadigiRouter",
        auto_install: true,
      },
    });
    mocks.saveOtaSettings.mockResolvedValue(github);
    await render(github);
    expect(container.textContent).toContain(
      "Update source: GitHub Releases · JenicoMadigi/MadigiRouter",
    );
    await act(async () => {
      button("Settings")!.click();
    });
    const repo = container.querySelector<HTMLInputElement>("#ota-github-repo")!;
    expect(repo.value).toBe("JenicoMadigi/MadigiRouter");
    expect(container.querySelector("#ota-server-url")).toBeNull();
    const autoInstall =
      container.querySelector<HTMLButtonElement>("#ota-auto-install")!;
    expect(autoInstall.getAttribute("aria-checked")).toBe("true");
    // Switching to the documented OTA service shows its fields instead.
    await act(async () => {
      container
        .querySelector<HTMLButtonElement>('[data-testid="ota-source-server"]')!
        .click();
    });
    expect(container.querySelector("#ota-server-url")).not.toBeNull();
    expect(container.querySelector("#ota-github-repo")).toBeNull();
    await act(async () => {
      container
        .querySelector<HTMLButtonElement>('[data-testid="ota-source-github"]')!
        .click();
    });
    await act(async () => {
      button("Save")!.click();
    });
    expect(mocks.saveOtaSettings).toHaveBeenCalledWith(
      expect.objectContaining({
        source: "github",
        github_repo: "JenicoMadigi/MadigiRouter",
        auto_install: true,
      }),
    );
  });

  it("downloads, confirms and installs an offered update", async () => {
    await render(configured({ phase: "available", release }));
    mocks.downloadOta.mockResolvedValue(
      configured({
        revision: 3,
        phase: "ready",
        release,
        downloaded_bytes: 2048,
        total_bytes: 2048,
      }),
    );
    await act(async () => {
      button("Download")!.click();
    });
    expect(mocks.downloadOta).toHaveBeenCalledTimes(1);
    expect(button("Install")).toBeTruthy();
    expect(container.textContent).toContain("2.0 KiB / 2.0 KiB");
    mocks.installOta.mockResolvedValue(
      configured({ revision: 4, phase: "installing", release }),
    );
    await act(async () => {
      button("Install")!.click();
    });
    // Installation asks for confirmation first.
    expect(mocks.installOta).not.toHaveBeenCalled();
    expect(document.body.textContent).toContain("Install 1.0.4?");
    const confirm = Array.from(document.querySelectorAll("button")).find(
      (b) => b.textContent?.trim() === "Install now",
    )!;
    await act(async () => confirm.click());
    expect(mocks.installOta).toHaveBeenCalledTimes(1);
  });

  it("follows host events and reports failures", async () => {
    await render(configured());
    expect(emit).toBeTypeOf("function");
    await act(async () => {
      emit?.(
        configured({
          revision: 5,
          phase: "error",
          error_code: "checksum",
          error_detail: "file sha256 is 00, want ff",
          last_report: {
            at: "2026-12-26T00:00:00Z",
            version: "1.0.4",
            result: true,
            description: "成功",
            delivered: false,
          },
        }),
      );
    });
    expect(container.textContent).toContain("Failed");
    expect(container.textContent).toContain(
      "The downloaded file failed verification",
    );
    expect(container.textContent).toContain("file sha256 is 00, want ff");
    expect(container.textContent).toContain("queued for retry");
    mocks.retryOtaReport.mockResolvedValue(configured({ revision: 6 }));
    await act(async () => {
      button("Resend report")!.click();
    });
    expect(mocks.retryOtaReport).toHaveBeenCalledTimes(1);
  });
});
