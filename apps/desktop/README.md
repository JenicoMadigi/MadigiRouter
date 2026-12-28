<!-- markdownlint-configure-file { "MD013": { "tables": false } } -->

# MAR Desktop Settings

[Return to home page](../../README.md) · [Build from source code](../../CONTRIBUTING.md)

When connecting to the API provider and client for the first time, please read the "Getting Started" on the home page. This article describes desktop and gateway settings for daily use.

## Gateway and Network

- **Start and Stop**: The gateway can be started automatically with the application, or it can be started, stopped or restarted manually. After the gateway is stopped, the client cannot call the native interface.
- **API address**: used by default
  `127.0.0.1:8317`. If the port is occupied, an idle port will be used instead; please copy the actual address displayed on the interface.
- **Modify Port**: Restart the gateway after saving the new port, and the client must also update the address.
- **System Proxy**: Enabled by default. After switching settings or changing system proxies, restart the gateway to apply. Manual HTTP/HTTPS and SOCKS5 proxies are currently supported, PAC/WPAD automatic proxy scripts are not supported.
- **Request body size limit**: in MiB, `0`
  Indicates no local cap. It takes effect after saving and restarting the gateway; the API provider's own restrictions still apply.

## Appearance and Window

You can choose to follow the system, light or dark appearance, and the modification will take effect immediately.

When closing the main window, you can choose to hide it in the tray or exit the app. Hiding to the tray leaves the gateway running. Clicking the tray icon will expand the panel, displaying the gateway status, current API address, today's usage and subscription quota, and providing operations for opening the window, starting and stopping the gateway, and exiting; the panel content can be found in
**Settings → Tray Panel**
Medium adjustment. "Exit" will exit the application and stop the gateway. Restarting an already running MAR will display the original window.

Automatic startup after logging into the system can be enabled in the settings.

## Privacy model

Rule detection does not require downloading the model. If you wish to use the local privacy model, in **Security Policy**
Select the model and quantified version, and then enable them after downloading is complete.

- **Pause and Resume**: Pause will retain the downloaded content; resume or retry will try to resume the download. Unfinished downloads can be continued after restarting the app.
- **Cancel and Delete**: The records and download files of this installation will be deleted. Models being used by a policy need to be deselected before they can be deleted.
- **Local Import**: You can choose a prepared model directory or the supported `.onnx`
  file. The network share needs to be mounted as a local path first. The application will verify and copy the required files to its own model directory.
- **Detection Failure**: When the model cannot be loaded or run, the request will be rejected; privacy detection will not be automatically skipped.

Model weights require additional disk space and memory. Check the resource estimate of the interface before enabling it, and use a trial run to confirm the detection effect.

## Request logging and diagnosis

Request records can help identify the actual API provider, model, protocol used, time taken, and failure reasons. Text capture is turned off by default; when you need to view the text, follow the interface prompts to turn it on separately.

The Agent diagnostic function in settings can install the AstrLink Debug debugging skill for supported tools (the internal skill name maintains the upstream naming), which is used to read request records and execution traces. Before sharing your diagnosis, check whether it contains private information.

The installation pop-up window supports checking one or more detected tools, such as only for Grok
Build installs the Skill and MCP.

You need to select the target for the first installation; when you open it again, the installed tools will be pre-selected. The writing path is updated with the selection, and unchecking it will not uninstall the existing configuration. "Uninstall" still removes MAR-managed diagnostic installations from all tools.

## Install dependencies

| Platform | Description |
| ----------- | ---------------------------------------------------------------------------------------------------------------- |
| macOS | Requires macOS 13.4 or newer; available in Apple Silicon and Intel builds respectively |
| Windows x64 | The installation program includes the Visual C++ runtime library, which may require administrator rights during installation; WebView2 may require online installation |
| Linux x64 | `.deb` For Debian 12 or compatible new version distribution, use `sudo apt install ./installation package file name.deb` to install and resolve dependencies |

Local privacy models need to be downloaded or imported separately.