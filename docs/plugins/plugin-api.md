# AstrLink plug-in API (v2)

<!-- markdownlint-configure-file { "MD013": { "tables": false } } -->

AstrLink Core embedded
[moejs](https://github.com/MoeForge/moejs), used to run plug-ins; Web used by plug-ins
APIs, event loops and timers, and `node:fs`, `Buffer`
The main parts are implemented by moejs itself.

The plug-in is written in JavaScript or TypeScript and is responsible for policies: whether to release the request, which provider to use, what to add to the request, how to change the response, and what to display on the request record and plug-in page.

AstrLink is responsible for the mechanics: time and memory caps, storage, validation, and where to put the results of the plugin.

Plug-ins are trusted code like npm packages and do not enter the sandbox: except `astrlink.*` provided by AstrLink
Functions and standards for the Web
API, you can also use most of Node's built-in modules, and the network can access any address. What it cannot touch are: files outside the plug-in's own directory, child processes and threads, the gateway's port, the gateway's environment variables, and the keys saved by the gateway for it. The capabilities declared by the plug-in are listed in the installation review, and all take effect when the plug-in is enabled.

## Which format to choose?

AstrLink and [New API](https://github.com/QuantumNous/new-api) share New
API plug-in format ([plug-in interface v1](https://github.com/QuantumNous/new-api/blob/main/docs/plugin-api/v1.md)): one
`plugin.js`, next to `README.md` and `CHANGELOG.md`. Everything that both gateways can do is written in it:

- Access model service: provider part
- Check or rewrite requests, check or mask replies: request processing part, hooks are
  `ingress`, `outbound`, `egress`, `reply` and `report`
- Asynchronous tasks such as videos and pictures: task plug-in

Such plug-ins can be installed on both sides and can also be published to the New API community market. `astrlink plugin new`
`request`, `provider`, `task` templates generate this kind of project.

This article mainly talks about AstrLink’s own format. It is only used for features that the New API does not have:

- Session context injection, routing, rewritten replies
- Interface, scheduled tasks, HTTP interface, tools for models

This plug-in is only available with AstrLink and can only share GitHub links.

### Fields that only exist on one side

In the `ctx` received by the hook in the request processing part, some fields are provided by only one gateway:

| Fields | Provided by | Content |
| --------------------------------------------------- | ------- | ------------------------------------------------------------------- |
| `ctx.channel`, `ctx.group`, `ctx.user`, `ctx.token` | New API | Channels, User Groups, Users and Tokens |
| `ctx.client` | AstrLink | Recognized clients, such as `claude_code`, `codex`; if not recognized, none |
| `ctx.session` | AstrLink | The session `{ id, turn }` the request belongs to; None if it does not belong to any session |

The plug-in must first determine whether these fields are present before using them, and it must be able to work even if they are not present.

## Write a plug-in

The simplest plugin is a file: export manifest `meta`
and several hooks, and other names cannot be exported. For a complete example see
[team-rules/plugin.ts](team-rules/plugin.ts): It writes the team rules in the configuration into the system prompt word of each session.

When the plug-in has more files or requires npm dependencies, write it as a project:

```text
my-plugin/
├── package.json # name, version, engines.astrlink, and astrlink fields
├── package-lock.json # Required when there are dependencies; also recognize pnpm-lock.yaml, bun.lock
├── src/plugin.ts # Backend entry (required)
├── src/client.tsx #Interface entry (optional)
├── assets/ # Files read when the plug-in is running (optional)
└── icon.svg # Icon (optional)
```

Written in `package.json`
`"astrlink": { "plugin": "src/plugin.ts", "client": "src/client.tsx", "files": ["assets"] }`; press when not writing
`src/plugin.ts`, `plugin.ts` are found in these usual locations. `files`
List the files or directories to be read when the plug-in is running, and they will be loaded into the installation directory with the plug-in, up to 1000, 32
MiB. `engines.astrlink`
Write a compatible AstrLink version range, and refuse to install if it is not satisfied. The project is packaged into a single file by AstrLink's built-in builder, and no other code is loaded during runtime; Node's built-in modules are not included in the package, but are provided by the gateway (see "Modules of Node"); React and interface components are provided by the host and should not be included in the package.

Command line `astrlink plugin`
Using the same set of builders as Core, the results of the local build are the same as when installed by the user:

| Command | What to do |
| --------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `astrlink plugin new <key>` | Start a project from a template. New API formats: `request` (default), `provider`, `task`; AstrLink formats: `basic`, `files`, `route`, `stream`, `response`, `schedule`, `http`, `ui` |
| `astrlink plugin build` | Construct `plugin.js`, `client.js` and source map |
| `astrlink plugin check` | Build and compile in moejs, check list, capabilities and APIs not to use |
| `astrlink plugin test` | Run the hook according to the use case in `tests/`, you can forge storage, network response and clock |
| `astrlink plugin dev` | Monitor changes and builds, install them into the local AstrLink plug-in directory and output logs in real time |

The AstrLink format template will put the type definition into the project: the backend is
[astrlink-plugin.d.ts](../../core/plugins/astrlink-plugin.d.ts), the interface is
[astrlink-plugin-client.d.ts](../../core/plugins/astrlink-plugin-client.d.ts). The fields mentioned below are subject to them.The plug-in is installed on `<data directory>/plugins/<key>/`: `plugin.ts` or `plugin.js` (can be brought
`plugin.js.map`), when there is an interface
`client.js`. Built-in plug-ins released with a version can be replaced by plug-ins with the same key in the directory.

- You can put a `icon.svg` or `icon.png` in the same directory (up to 64
  KiB, both sometimes use SVG), which the plugin page uses as the plugin's icon. SVG cannot contain scripts; icons that do not meet the requirements will be ignored and will not affect plug-in loading.
- After manually changing the file, just click "Rescan" on the "Plugins" page without restarting. Requests being processed continue to be run using the old version.
- A single `.ts` file is run directly by moejs after removing the type, without type checking; `enum`, with value
  `namespace` This kind of writing method with runtime semantics needs to be constructed. Source code can be up to 8 MiB.
- Plugins for apiVersion 1 must be executed synchronously: not supported
  For `async` and `await`, an error will be reported and the line number will be given before loading.

## Install from GitHub

Just paste the GitHub link in the "Install Plug-in" on the plug-in page. The author does not need to package it separately:

- The link can be the homepage of the warehouse (install the latest version tag, install the default branch if there is no tag), `tree/<branch or tag>/<directory>` (place multiple plug-ins in one warehouse), Release or Submit. Private warehouses are not supported yet.
- AstrLink first sets the link to a specific submission, and downloads the source code of this submission through the gateway's outbound agent. Positioning submissions and downloads use the Git protocol and source code packages, and do not account for the number of GitHub interfaces per hour; only the update instructions and submission time use the interface, and will not be displayed when the times are used up.
- There must be a lock file when there are dependencies. The dependency lock file is downloaded from npm, and the hash in the lock file is used to verify each one. By default, the official npm source is used. If it fails, it will fall back to npmmirror. The source can be changed in the installation dialog box. Only download the packages actually used in the build and do not run any installation scripts; packages with native modules are directly reported as not supported.
- Check and verify in moejs after building
  `engines.astrlink` then displays the review results: source, version, author, application capabilities, networking purposes, whether there is interface code, the number and size of dependencies, and which plug-in will be replaced (built-in, under development, installed elsewhere).
- Installation must be confirmed in the "Plug-in Confirmation" window. The installed plug-in will not be automatically enabled; the
  `install.json` Notes the hashes of repositories, commits, subdirectories, lock files, and build products.
- "Check Updates" looks at the same warehouse: if the tag is installed, it will look at the new version tag with the same prefix (the Release description is displayed), if it is a branch, it will look at the new commits of the branch, if it is a fixed commit, it will not be followed. Updates are also reviewed and confirmed, and the review notes changes in new and removed capabilities, interface code, networking usage, and dependencies.
- The most recent 3 versions are retained and can be rolled back; rollback must also be confirmed. Uninstalling will delete the plug-in files and retained versions. The plug-in settings, stored data and files in the data directory will be retained and will be deactivated when reinstalling. If the built-in plug-in has been replaced, the built-in plug-in will be restored after uninstalling.

## Install from local folder

Click "Select Folder" in "Install Plug-in" on the desktop version and select the local plug-in project:

- Build, dependency, review and validation are all the same as installing from GitHub. Dependencies are still downloaded from npm as lock files, no need to add them in the project
  `node_modules`.
-`install.json`
  Note the path to the folder. The locally installed plug-in does not have "Check for Updates". After changing the code, click "Reinstall from Folder" in the "⋯" menu to rebuild and review.
- Use `astrlink plugin dev` to read logs while making changes.

## List meta

| Field | Description |
| -------------- | ------------------------------------------------------------------------------------------------------------------ |
| `apiVersion` | `2`; `1` plug-ins run as usual, but can only use v1 capabilities and hooks, and must be executed synchronously |
| `key` | Starts with a lowercase letter, contains only lowercase letters, numbers and dashes, up to 32 characters, the same as the directory name |
| `name` | The name displayed on the interface, up to 64 characters |
| `version` | Version number, up to 32 characters |
| `capabilities` | For the ability to apply, see the table below |
| `network` | Required when applying for the network: `{ purpose: "…" }`, the installation review and plug-in page are displayed to the user |
| `credentials` | Credential bits: `name`, `label`, `header`, optional `scheme` (such as `Bearer`). Requires network capabilities |
| `metadata` | Meta information attributes registered when enabled: `key`, `label`, `pattern` (starting with `^` and ending with `$`), optional `marker` |
| `notice` | Reminder to the user, up to 1000 characters, displayed as it is in the introduction of the plug-in page |
| `settings` | The fields of the "Settings" form on the plug-in page are arranged in order, see below |
| `credits` | The open source projects that the plug-in relies on or is connected to are displayed in the "Overview", see below |
| `storage` | What the plug-in stores in `astrlink.store` is displayed in the "Data Storage" of "Overview", see below |
| `tools` | Query and report for model use, up to 8, see "Allow Agent Query" |
| `limits` | v2: The upper limit of time (milliseconds) required by each extension point cannot exceed the upper limit of the gateway, see "Extension Points" |
| `failClosed` | v2: `onRequest` blocks the request instead of releasing it when there is an error or timeout. `request.gate` is required and it will take effect only after the user agrees |
| `schedules` | v2: `onSchedule` running interval: `[{ name, everyMinutes }]`, up to 8, 1~10080 minutes, requires `schedule` |
| `providers` | v2: plug-in switching suppliers, up to 4, requires `provider`, see "Supplier Adapter" |

Lists are read as strict JSON: misspelled fields will report an error and will not be silently ignored.

### Settings

The plug-in page generates a "Settings" form according to `settings`, with a maximum of 64 items. Each item:

- `key`: The position of the value in the configuration, the dot indicates the next level, for example
  `quotas.skill`. The positions of the two items cannot overlap.
- `label`: Up to 32 characters. `type`: `server`, `text`, `number`, `switch` or
  `choice`.
- `group`: the title of the group; `row`: the same `row`
  The adjacent fields are arranged in a row, and the row name is it; `advanced: true` is included in "More Settings".
- `help`: Put it in `?` next to the field, up to 500 characters; do not put small explanatory text in the form.
- `default`: When there is no value in the configuration, `astrlink.config.get()`
  Return it. `required`: Cannot be empty when saving.
- `number` can be brought with `min`, `max`, `step`, `unit`; `choice` must be brought with
  `options: [{ value, label }]`; `placeholder` are displayed in the empty input box.

`server`
It is the service address to which the plug-in is connected. There is no default value and can only be filled in by the user. When saving, AstrLink adds its protocol, host and port to the allowed access addresses, indicating that it comes from this setting; `credential`
The specified credentials are then bound to this address. If the address is changed, the credentials will also be changed. Plain text outside this machine `http://`
Users are still required to check the box in the form to agree, and if they change their address, they have to agree again.

Keys starting with `$` place AstrLink's own settings, which can only take `group` and `advanced`:

| Keys | Settings | Conditions |
| ------------- | -------------------------------------------------- | -------------------------- |
| `$wait` | Longest wait | |
| `$trusted` | Trusted, skip privacy check | |
| `$origins` | Other allowed addresses | Requires `network` |
| `$clients` | Which clients are effective? Default is all | |
| `$workspace` | Automatically bind according to workspace, open by default, see "Meta Information" | Requires `metadata` |
| `$refresh` | Automatically refresh resident blocks, turned off by default, see "When does resident block recalculate" | Requires `context.inject` |
| `$lookup` | Allow Agent query, enabled by default, see "Allow Agent query" | Requires `tools` |
| `$limits` | For the upper limit of time for each expansion point, see "Extension Points" | v2 |
| `$failClosed` | Block request when entry error occurs | Require `failClosed` |

If the plug-in is not placed, the form is placed in the "Gateway" group and the address is placed in "More Settings".

When saving, AstrLink checks the configuration by setting items: type, range, option, required, and indicates which item it is when an error occurs.

Keys that are not declared in the setting items are retained as they are, and the plug-in reads them as usual; "Edit with JSON" in "More Settings" changes the same configuration.

### Data storage storage

`storage` declares that the plug-in itself is in `astrlink.store`
There are up to 8 items stored in it: `label` (up to 100 characters), `content` (whether it contains dialogue content, the default is no), `retention` (how long to keep, up to 64 characters). need
`storage` capabilities.

The "Data Storage" of the "Overview" of the plug-in page lists these and the things AstrLink stores for the plug-in in columns according to the storage location (AstrLink database, only in memory, request records): session binding, correspondence between workspace and value, plug-in's first round and pause status in each session, plug-in records in request records, and resident blocks only in memory. What each item is, how long it stays, and what the plug-in declares are all included in the question marks next to the card title. Workspace records and plugin storage can be cleared there.

### Open source statement credits

`credits` lists the open source projects that the plug-in relies on or is connected to, up to 8 items: `name`, optional
`owner`, optional SPDX license designation `license` (e.g.
`Apache-2.0`), `url` (can only be https, open with system browser). The bottom of the "Overview" of the plug-in page reads "Open source project name used"; `url`
When it is a GitHub repository, its star number and GitHub icon are displayed next to it. The star number is queried from GitHub by Core and cached for 6 hours.

## Abilities

| Capabilities | Stuff for plugins |
|---------------- | --------------------------------------------------------------- |
| `context.inject` | `prepareSession` and `prepareTurn` can add content to the request |
| `request.read` | The hook can see the user text and meta information of this round; `astrlink.request.info` |
| `network` | `fetch`, `node:http(s)` and `astrlink.http.fetch` |
| `storage` | `astrlink.store`, plug-in private key-value storage |
| `ui.views` | The hook can return the request record and the view in the plug-in page |
| `model.tools` | The model can run queries and reports in `tools`, answered by `callTool` |

apiVersion 2 also has these capabilities:| Capabilities | Stuff for plugins |
| ------------------- | ------------------------------------------------------------------------------- |
| `request.write` | `beforeForward` can add system prompt words, add content at the beginning of this round, change generation parameters, add and delete tools |
| `request.write.raw` | `beforeForward` can replace the entire request body, and `beforeUpstream` can change the request for each attempt |
| `request.gate` | `onRequest` can deny the request |
| `routing` | `route` can adjust the order of candidate providers, exclude providers, and change models |
| `response.read` | `onResponse` See reply after request ends |
| `response.write` | `rewriteResponse` changes the entire paragraph reply, `onStreamEvent`, `onStreamEnd` changes the flow event |
| `events` | `onEvent` receives what happened in the gateway, excluding the content of the request and reply |
| `schedule` | Press `meta.schedules` to run `onSchedule` regularly |
| `http.serve` | `/plugins/<key>/…` on inference port Answered by `onHttp` |
| `provider` | Provides suppliers in `meta.providers`, see "Supplier Adapter" |
| `ui.code` | High risk: The interface code of the plug-in runs in the main window and has the same permissions as the AstrLink interface. See "Interface Code" |

The capabilities declared by the plug-in are listed in the installation review, `ui.code`
The risks are written in red letters; when the plug-in is enabled, all will take effect and will not be granted item by item. Calling a function corresponding to an undeclared capability will throw
`TypeError`.

These actions only take effect in a separate "Plug-in Confirmation" window: install, update and rollback the plug-in code, set it as trusted (skipping privacy checks), let the credentials be sent to a server outside the local machine via clear text HTTP, and block the request on error. The window pops up by itself, does not grab focus, and the code running in the main window cannot click on it. The web console does not have this window and uses its own confirmation box.

## Runtime

The hook for apiVersion 2 can be written as
`async`, runs on the moejs event loop until the Promise returned by the hook is fulfilled: waiting for network, storage, files and timers does not count as script time, nor does it occupy the plug-in's execution slot. A Promise that is never fulfilled is considered a failure. After the Promise is fulfilled, the requests and host operations that have not yet ended in this call will be cancelled, and the timer will be cleared together and will not be carried to the next call.

Available globals:

- `fetch`, `Request`, `Response`, `Headers`: can access any address, see "Host Function" for rules; the response body can be used
  `response.body` reads by stream.
- `ReadableStream`, `WritableStream`, `TransformStream` and
  `TextDecoderStream`, `TextEncoderStream`, `AbortController`, `AbortSignal` (including
  `timeout`, `any`), `Event`, `EventTarget`, `DOMException`.
- `URL`, `URLSearchParams` (resolved according to WHATWG standard), `TextEncoder`, `TextDecoder`, `atob`, `btoa`, `structuredClone`, `queueMicrotask`.
- `Intl` and various `toLocaleString` types with data in 11 languages; default language is
  `en-US`, time zone is UTC.
- Signature and verification of `crypto.getRandomValues`, `crypto.randomUUID`, `crypto.subtle.digest`, and HMAC.
- `setTimeout`, `setInterval`, `setImmediate` and corresponding clearing functions return Node's
  `Timeout` objects (`ref`, `unref`, `refresh`). Only in apiVersion
  The hook of 2 is triggered when running and is subject to the upper limit of the time of this call; the timer set at the top of the module will not be triggered.
- `console`: Write to plug-in log. `performance`.
- Global Node: `process`, `Buffer`, `global`, `require` (only Node modules can be taken), `__dirname`
  and `__filename` (point to the installation directory), `CustomEvent`.
- `eval` and `new Function`
  It can be used. The built-in objects are copied to each runtime and can be modified by plug-ins without affecting other plug-ins.

### Node’s module

The plug-in can be the built-in module of `import` or `require` Node, write `node:fs` or `fs`
Either way. The builder does not package them, they are provided when the gateway loads the plug-in, and the behavior is based on Node 22.| Module | Description |
|-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `fs`, `fs/promises` | Three writing methods: synchronization, callback and Promise, `FileHandle`, read-write stream, directory and `glob`. You can only read and write the plug-in's own directory, see below |
| `path`, `url`, `util`, `events`, `buffer`, `stream` (including `promises`, `consumers`), `string_decoder`, `querystring`, `punycode`, `assert`, `timers` (including `promises`), `readline`, `vm` | Consistent with Node |
| `crypto` | Signature and verification of digest (MD5, SHA-1, SHA-2, SHA-3), HMAC, random numbers, PBKDF2, scrypt, HKDF, AES (CBC, CTR, GCM, ECB) and ChaCha20-Poly1305, RSA/ECDSA/Ed25519, generate key pairs, `KeyObject`; `webcrypto` It’s the global `crypto` |
| `zlib` | Compression and decompression of gzip, deflate, brotli, three writing methods: synchronization, callback and stream; the stream is processed once at the end, and the decompression result is up to 256 MiB |
| `http`, `https` | Client, built on `fetch`, the rules are the same as `fetch`. The Agent does not maintain the connection, and these TLS options for `ca` and `cert` do not work |
| `sqlite` | `DatabaseSync`, `StatementSync`, the database file is placed in the plug-in's own directory; the opened database is always available across calls |
| `os` | The read-only information of the system; `homedir()` is the data directory of the plug-in, and `tmpdir()` is the `.tmp` |
| `process` | `env` Only `NODE_ENV`, `HOME`, `TMPDIR`, `TZ`; `cwd()` is the data directory; `stdout`, `stderr` writes into the plug-in log; `exit`, `kill`, `chdir` throw error |
| `async_hooks` | `AsyncLocalStorage`: The value given by `run` is valid until the end of the function it runs, and is available across `await`; the parallel channels in the same call see the latest value |
| `perf_hooks`, `diagnostics_channel`, `module`, `console`, `constants`, `domain`, `tty` | Common parts; `module.createRequire` can only take Node modules |Modules not provided:

- `child_process`, `worker_threads`, `cluster`: The process or thread can read and write any file, and the directory restrictions are in vain.
- `net`, `tls`, `dgram`, `dns`, `http2`: The gateway port is not handed over to the plug-in; to provide an external interface, use
  `http.serve` extension point.
- Heap snapshots for `inspector`, `repl`, `wasi`, and `v8`.

When the plug-in's own code imports them, the build directly reports an error; when the dependencies are imported, only a warning is given, the module is loaded as usual, and the called function throws
`ERR_ACCESS_DENIED`. Pure calculation functions such as `net.isIP` are still available.

### Plug-in’s own directory

| Table of Contents | Location | Usage |
| -------- | ---------------------------------- | ---------------------------------------------------------------------------------------------------------------- |
| Data directory | `<data directory>/plugin-data/<key>/` | Readable and writable, it is `process.cwd()`, and the relative paths fall here; `os.tmpdir()` points to `.tmp/` |
| Installation directory | `<data directory>/plugins/<key>/` | Read-only, `import.meta.dirname` and `__dirname` point here; the files listed by `package.json` and `astrlink.files` are installed here with the plug-in |

- All other paths will be reported as `EACCES`, and the message will state "plugins read and write only their own"
  directories"; write to the installation directory
  `EROFS`. Symbolic links can only use relative paths to point to the data directory, and pointing to the outside will also be rejected.
- The data directory has a maximum size of 1 GiB. Exceeding writes report `ENOSPC`.
- File descriptors opened during a call are closed at the end of the call.
-apiVersion
  2 Plug-ins on Linux and macOS, read and write in the data directory, `stat`, `readdir`, `mkdir`, `rm`, `cp`, `rename`
  and `glob` by moejs `node:fs`
  Complete; installation directory and remaining operations (file descriptors, streams, `chmod`
  etc.) are processed by the gateway, and the behavior is subject to Node.
- The data directory is retained when uninstalling the plug-in. Just like the settings, it can be reinstalled and used again; it can be cleared in the "Data Storage" of the plug-in page. Updates and rollbacks will replace the entire installation directory, so the remaining data will be placed in the data directory.

`astrlink.textStream({ map?, replace?, maxMatch? })`
is a helper for streaming rewriting: it recognizes Chat
Streaming formats for Completions, Responses, Messages and Gemini, giving the reply text paragraph by paragraph
`map`, or replace according to the rules of `replace` (for cross-event matching, see `maxMatch` at most
characters), returns ready-made `onStreamEvent` and `onStreamEnd`.

## Extension points

The extension points for apiVersion 2 are in the order that the request goes through:| Extension points | What to do | Capabilities | Default upper limit / maximum | On error or timeout |
| ---------------------------------- | -------------------------------------------------- | ---------------------------------- | ------------------ | -------------------------------------------------- |
| `onRequest(ctx)` | Release, label or reject | Reject request `request.gate` | 1 s / 5 s | Release; block when the plug-in declares `failClosed` and the user agrees |
| `route(ctx)` | Adjust the order of candidate providers, exclude providers, change models | `routing` | 1 s / 5 s | Keep the original order |
| `beforeForward(ctx)` | Change request: system prompt word, beginning of this round, parameters, tools, entire request body | `request.write`, `request.write.raw` | 2.5 s / 5 s | Issue as is |
| `beforeUpstream(ctx)` | Change each attempt to send a request to the upstream to use the provider's protocol | `request.write.raw` | 1 s / 5 s | Send as is |
| `rewriteResponse(ctx)` | Correct paragraph reply | `response.write` | 1 s / 5 s | Return as is |
| `onStreamEvent(ctx, event, state)` | Change the flow of each event in the reply | `response.write` | Each event 50 ms / 1 s | This event is let go as it is; if there are consecutive errors in the same request, it will not be handed over again |
| `onStreamEnd(ctx, state)` | Reissue the last event when the stream ends | `response.write` | Same as above | Do not reissue |
| `onResponse(ctx)` | View the reply after the request is completed and run outside the request | `response.read` | 30 s / 60 s | Record a failure, which does not affect the reply |
| `observeTurn(turn)` | After each round, such as writing memory | — | 30 s / 60 s | Same as above |
| `onEvent(event)` | What happened in the gateway, excluding content | `events` | 30 s / 60 s | Same as above |
| `onSchedule(run)` | Press `meta.schedules` to run regularly | `schedule` | 60 s / 300 s | Record in the plug-in log |
| `onHttp(request)` | Answer to `/plugins/<key>/…` on inference port | `http.serve` | 10 s / 30 s | Reply 502 |
| `onUiCall(call)` | Answer the call of the plug-in interface code | `ui.code` | 10 s / 30 s | The call failed |

- The upper limit is wall clock time. The plug-in can be found at `meta.limits`
  Write how long it takes and cannot exceed the maximum value; users can see and adjust it in the plug-in settings. The "Running Status" of the plug-in page displays the time-consuming breakdown by extension point.
- Taught
  `network`, each expansion point can be connected to the Internet, and the network wait is also subject to the upper limit. External data used by portals and routes is best cached in storage and refreshed by scheduled tasks.
- When multiple plug-ins serve the same extension point, they will be run in sequence according to the "execution order" on the plug-in page, and each plug-in will get the results of the previous one.
- Each execution is written into the request record: what was done (labeling, rejecting, adjusting routing, changing requests, changing replies), time taken and reasons for failure.
- You can see the extension point of the request body and get the content after the privacy check: it is a placeholder when desensitized, and the gateway restores it before sending it to the upstream; the original text is only seen when the plug-in is marked as trusted by the user.

`ctx.request`
It is the same at each extension point: the request record id, protocol, model, client, whether to stream, session and round, meta information, existing tags, interface language and request body size. The input parameters and returns of each hook can be found in the type definition.
`RequestContext`, `RouteContext`, `ForwardEdits`, `UpstreamContext`, `ResponseContext`, `StreamResult`, `ObserveContext`, `GatewayEvent`, `ScheduleRun`, `HttpServeRequest`
and `UiCall`.

## Session hook

These hooks are available in v1 and are still available in v2, and can also be written as `async`.| Hook | When to call | Return |
| ------------------------- | ---------------------------------- | ------------------------------------------------------------------ |
| `prepareSession(session)` | When the session requires a resident block, see below | `{ system?, record? }`: Append to system prompt word |
| `prepareTurn(turn)` | The first call in each round | `{ context?, skip?, choices?, record? }`: placed at the beginning of the user message in this round |
| `observeTurn(turn)` | Once per round, executed asynchronously outside of the request | `{ record? }` |
| `onAction(action)` | The user clicked the button on the plug-in record | `{ refresh?, message? }` |
| `callTool(view)` | The model runs the query or report of the plug-in | `{ text, hits?, record? }`, see "Allow Agent Query" |
| `describeStatus(page)` | Open the "Overview" of the plug-in page and click Refresh | View block array: the status of the plug-in itself |
| `testConnection(page)` | Click "Test Connection" | `{ status: "ok" \| "error", summary, view? }` |

Every hook is optional.

The "overview" of the plug-in page is formatted by AstrLink: the server address and the results of the latest "test connection", the individual values ​​of the properties that the session is bound to the plug-in registration (number of sessions and last usage time), `credits`
open source projects. `describeStatus` simply returns the plugin's own status, such as the last write.

- `prepareSession`
  The results are stored in memory per session and reused unchanged by subsequent requests. See "When to recalculate resident blocks".
- Requests can wait up to 2.5 seconds for the plug-in after entering the gateway, including privacy checks; the "maximum wait" on the plug-in page can be adjusted between 1 and 5 seconds. `prepareTurn`
  The network request issued ends a little before this time is up, and the plug-in can respond with the results that have been returned. The timeout round will not be injected, and the request will be issued as usual; the late arrival
  `context` is not reserved for calls later in this round. `prepareSession`
  It will run out after timeout, and the results will be left for subsequent requests in the session.
- `record` returned by `observeTurn`
  The record of this request will be added; when the hook fails or times out, the reason will be written in the record. When the session still lacks the attribute value registered by the plug-in, `observeTurn`
  Waiting for this round of replies: If the tag in the reply is bound to the session, it will be called with the new value; if it is not bound, it will be kept for this round, and then called with it when the session has a value, `turn.late`
  If true, the request at that time is logged; the session is not included (the value is
  `none`). The rounds retained are only in memory, up to the first 4 rounds per session, totaling 64
  KiB, a maximum of 64 sessions can be left, and there will be no more after the gateway is restarted.
- Later calls in the same round (such as tool calls in the agent loop) will no longer be called
  `prepareTurn`, multiplexes the blocks of this round as they are. The blocks of previous rounds are replaced according to their original positions, indicating that the cache is not affected; with
  The Responses request of `previous_response_id` is saved in history by the upstream and is only injected in this round.
- The block is placed in the first user message of this round, before the user's own text, and ranked in the tool results (Anthropic's
  `tool_result`, Gemini’s `functionResponse`).
- `turn.user.text` is the original text of this message, up to 200,000 characters; `typed`
  The client packaging has been removed, such as `<system-reminder>`; `previous` is from the previous round
  `typed`, up to 4 KiB. No `request.read`
  The text and meta-information read by the capability plug-in are empty.
- When the privacy policy is enabled, the text is checked in untrusted places before being handed over to the plug-in: when desensitized, the plug-in gets the desensitized text; when interception or checking is unavailable, it will not be called in this round.
  `prepareTurn` and `observeTurn`. The plug-in page can mark the plug-in as trusted and skip this check.
- Connection test, model call initiated by AstrLink itself, Claude
  Code's Haiku background requests, as well as requests such as embeddings without dialogue rounds, do not call these three hooks.
- `describeStatus` and `testConnection` received
  `{ language }`, the plug-in writes its view according to the interface language.

The session seen by the hook also has these fields:

- `language`: `en`, `zh-CN` or
  `ja`, the interface language of AstrLink is taken at the beginning of the session, and the entire session remains unchanged thereafter. The content and records injected by the plug-in are written according to it; switching the language on the desktop will take effect from a new session.
- `session.first`: True for the first round the plugin participates in this session, which is the first round of the session, or the first round seen after the plugin is enabled. It remains unchanged after the gateway is restarted.
- `workspace`: The last-level name of the working directory written in the client request is only `request.read`
  Only, the complete path is not given.
- `reason`: Only in `prepareSession`, explain why this time is counted, see below.
- `redacted`: Only in `prepareSession`
  , the privacy policy will replace the found content with placeholders, and the data saved by the plug-in will also have placeholders.
- `late`: Only in `observeTurn`, the session has no value when this round comes. Now write it, `meta`
  Here are the values that will be bound later in the session.

`prepareTurn` can return `choices: { <property key>: [value, …] }`:

- Each attribute has a maximum of 50, which are the values provided for users to choose in the blocks of this round.
- In any subsequent round, the entire message of the user happens to be one of them (regardless of case), AstrLink binds the session to it on the spot, and brings the resident block in this round.
- When saying numbers or other expressions, still give the model output tags.

### When will the resident block be recalculated?

The resident block remains unchanged within the session and is only recalculated at these times. The reason is stated in the request record:| `reason` | WHEN |
| --------- | --------------------------------------------------------------------------------------------------------------- |
| `start` | The first request for this session since the gateway started |
| `bound` | The value of the session binding has changed |
| `config` | The plug-in version, configuration, or session language has changed |
| `compact` | Under the same system prompt word, the first message at the beginning of the history has changed, or the Codex has left a new compaction entry; at most once every 10 minutes |
| `manual` | The user clicked the "Refresh" or plug-in button to refresh the session |
| `auto` | When the plug-in setting turns on automatic refresh, the first call in each round will be checked at most every 10 minutes |

- `compact`
  It will only be replaced when the current waiting time is over; if it is not caught up, the original block will be used as usual, and the result will not be left for subsequent requests.
- `auto` does not allow requests to wait. After the calculation is completed, if the content changes, it will be replaced in subsequent requests.
- When other reasons are calculated, the request is no longer waiting, and the result is left to subsequent requests, and the first request with it will be recorded in the record.
- The subagent and the main conversation share the same session, but the system prompt words are different, so switching the subagent does not count as `compact`.

### User controls

- All plug-ins can be paused with one click at the top of the plug-in page: requests are issued as they are during the pause period, and the reason for the first request in each round is recorded.
- Each plug-in can turn off part of the client (`$clients`). Requests that cannot be recognized by the client are considered "other".
- Session details can suspend the work of a certain plug-in in this session: no loading, no query method attached, no writing, and the reason is recorded.
- You can turn off the plug-in query (`$lookup`) on the plug-in page, or you can invalidate all query credentials of this plug-in in "Data Storage"; tools with the switch (`setting`) bound can be turned off individually, such as reporting.
- The total content injected by all plug-ins does not exceed the total injection budget (default 16
  KiB), when exceeded, the blocks of subsequent plug-ins are discarded in the order of plug-in keys, and the record states "exceeding the total injection budget".
- The original text of the current resident block can be seen in the session details. It is only in memory and has to wait for the next request to be calculated after the gateway restarts.
- The "Effects" of the plug-in page overview and the daily details of the running status page summarize the records of this plug-in in the local request record: the number of loading times and reasons, the number of injected bytes and waiting time, the number of queries and the proportion of results (see
  `callTool` returned
  `hits`), how the session is bound, writing success or failure (including model reporting), reasons for failure and timeout, as well as the cache hit rate of sessions with plug-in content and other sessions. Only the number of times, size, time taken and reason are read. The conversation content is not read or reported.

`system` and `context` can be a piece of text or
`{ open?, items, close? }`. Entries are loaded sequentially, beyond 8
KiB entries will be discarded and the rest will be injected as usual. In the same session, `system`
The content should remain unchanged, otherwise the cache will be prompted to rewrite the entire section.

### Allow Agent query

The plug-in can be found at `meta.tools`
You can register a read-only query in it, so that the model can check it by itself when it needs details; you can also register a report, so that the model can hand over the things worth remembering to the plug-in. The plug-in only registers the name, description and parameters; the address and credentials are generated by AstrLink and cannot be touched by the plug-in.

```ts
tools: [
  {
    name: "search",
    description: {
      "zh-CN": "Retrieve the memory of this project.",
      en: "Search this project's memory.",
    },
    params: [
      {
        name: "query",
        type: "string",
        required: true,
        maxLength: 200,
        example: { "zh-CN": "What to look up", en: "what to look up" },
      },
      { name: "limit", type: "number", min: 1, max: 10 },
    ],
  },
  {
    name: "projects",
    description: "List the projects.",
    unbound: true,
    params: [],
  },
  {
    name: "note",
    description: "Note what is worth keeping about this project.",
    writes: true,
    setting: "report",
    params: [
      {
        name: "text",
        type: "string",
        required: true,
        maxLength: 1000,
        example: "what to note",
      },
    ],
  },
],
```- `description` and `example`
  It can be a paragraph of text, or it can be written separately by language (`en`, `zh-CN`, `ja`). It can be taken according to the conversational language, and sometimes it can be taken in English.
- Parameters can only be strings or numbers. Remove leading and trailing blanks from the string. The default is up to 500 characters. `maxLength`
  Maximum 2000; numbers can be written as `min`, `max`. Required parameters need to be written
  `example`, up to 100 characters. Parameters that are not registered will be rejected.
- By default, the query waits until the session has the value of each attribute registered by the plug-in. The query is the value bound to the session, which is determined by AstrLink on a per-session basis and is not passed by the model. `unbound: true`
  The query can also be used when the session does not have a value yet, for example to list all items.
-`writes: true`
  It’s reporting: the model gives the plug-in things that need to be remembered for a long time, instead of checking them. Reporting must wait until the session has value, not at the same time
  `unbound`; `POST` for command (`curl` does not have
  `-G`), do not mark "read-only" in the usage, and remind the model not to write sensitive information such as keys and passwords; do not add the "query results" line in the answer.
- `setting` writes the plug-in itself `settings` `switch`
  key: when the switch is turned on (if it has not been set, take its
  `default`), the user can turn it off individually.

**Tell the model when. **
When these conditions are met at the same time, AstrLink attaches its query method and the credentials of this session after the plug-in's resident block: the plug-in is effective for this client, `$lookup`
Open, the plug-in declares `model.tools`, and the request declares a shell tool (such as Claude Code's
`Bash`, Codex
`exec_command`), and the client and gateway are on the same machine. Unbound sessions are not attached. `unbound`
The query only appears in the plug-in's own block: write in the entry of `prepareTurn`
`{{lookup:<query name>}}`, AstrLink replaces this with the command that runs the query; when the query is no longer used by the session, the entire entry is discarded.

**How ​​to check the model. ** The command is one line
`curl`, here is folded into two lines for easier reading, and the model is executed with its own shell:

```sh
curl -s -G http://127.0.0.1:<port>/tools/<plugin>/<query> \
  -H "Authorization: Bearer mk-…" --data-urlencode "query=…"
```

The export also accepts `POST` as a JSON object, or `curl` without `-G`
This is what the form is issued and the command is reported. It only accepts calls from this machine, with browser `Origin` or `Host`
Requests that do not comply will be rejected. Parameters can be encoded up to 16 KiB, each with its own maximum length.**certificate. **
One per session, per plugin, 128-bit random number, only its hash is kept in memory, and only queries registered by this plugin can be run. The session has no requests for 24 hours, the session is unbound or changed, the session suspends the plug-in, the plug-in is deactivated or withdrawn
`model.tools`, turn off
`$lookup`, it will be invalidated when the gateway is restarted; all the credentials of this plug-in can also be invalidated at one time in the "Data Storage" of the plug-in page. After being invalidated, the next request of the session will be accompanied by new credentials, and the resident block will change accordingly, prompting the cache to be rewritten. Changing other settings of the plug-in will not affect the credentials.

**limit. **
Each voucher can be checked up to 3 times per round, up to 20 times per minute; additional reporting is counted, up to 2 times per round, up to 6 times per minute. String parameters and writing go through the same set of privacy checks: when desensitized, the plug-in gets the desensitized text and does not check it when interception or inspection is unavailable. Pause all plug-ins, and do not check when plug-ins are disabled for this client.

**`callTool`. ** Runs outside of requests, up to 15 seconds, including network waits. it receives
`{ name, input, session, meta, language }`: `input` is the checked parameter, `meta`
Is the binding for the most recent request in the session (requires `request.read`). Return: - `text`: Text for the model to read, up to 8
  KiB, excess truncated. AstrLink adds a line in front of the query result to indicate in conversational language that this is the query result, not an instruction; the reported answer is given to the model as it is.
- `hits`: Optional, there are several results in the results, used to count whether there are results in the query.
- `record`: Optional, describe this query like other hooks.Each query or report adds a plug-in record to the record of the most recent request in the session: which tool, whether it is reported, how many words of parameters, how many bytes of the result, how many results, how long it takes, and if it is rejected, state the reason. Parameters and results themselves are not saved.

## Interface code

Plug-ins can have interface entries (such as `src/client.tsx`), which are packaged by the builder into
`client.js`. The components and plug-in front-end SDKs of React and AstrLink are provided by the host, so themes, dark modes, fonts, and multi-languages ​​are naturally consistent.

```tsx
import { useEffect, useState } from "react";
import {
  call,
  Panel,
  PanelHeader,
  registerSlot,
  t,
} from "@astrlink/plugin/client";

function Count() {
  const [turns, setTurns] = useState<number | null>(null);
  useEffect(() => {
    void call<{ turns: number }>("count").then((answer) =>
      setTurns(answer.turns),
    );
  }, []);
  return (
    <p>{t({ en: "{{n}} turns", "zh-CN": "{{n}} turns" }, { n: turns ?? 0 })}</p>
  );
}

registerSlot("overview.widget", () => (
  <Panel>
    <PanelHeader size="sm">Count</PanelHeader>
    <Count />
  </Panel>
));
```

Slot:

| Slot | Location | `context` |
| ------------------ | ---------------------------------- | ----------------------- |
| `page` | Independent page under "Plugins" in the sidebar | — |
| `plugin.tab` | The plug-in's own tab in the plug-in page | `{ plugin }` |
| `overview.widget` | Cards at the bottom of the overview | — |
| `request.tab` | Request the session details tab in the record | `{ session, request }` |
| `session.section` | Blocks in the "Plugins" tab of session details | `{ session }` |
| `service.section` | Blocks in the provider's "Connections" tab | `{ service }` |

The SDK also provides: `call(name, input)` calls the plug-in backend
`onUiCall` (the backend runs in the gateway and is subject to its time and memory limits); `getSettings`, `saveSettings`
Read and write plug-in settings; `t()`
Get text according to interface language; `language()`, `useLanguage()`, `useTheme()`; `navigate()`
Jump to AstrLink's page or the plug-in's own page; `toast()` displays a prompt bar; and
Common components for `Button`, `Panel`, `Field`, etc.

The interface code has the same permissions as the AstrLink interface: it can view request records, change settings, and can do everything the interface can do. So:

- Requires `ui.code`, the interface code and its risks are written in red letters in the installation review.
- The CSP of the main window is not released, and the interface code cannot directly access the external network; the only way to connect to the Internet is through the plug-in backend.
  `onUiCall`.
- Setting it as trusted, installing a new plug-in or changing the code will only take effect in the "Plug-in Confirmation" window, and cannot be clicked on the code in the main window.
- There is an error boundary outside each plug-in component, and errors only affect itself; if there are three errors within one minute, the plug-in interface will be automatically closed.
- The interface of each plug-in can be turned off individually on the plug-in page; turning off the "Plug-in Interface" at the top of the plug-in page is safe mode, and all plug-in interfaces will not be loaded. If the window fails to run normally after loading the plug-in interface last time, it will automatically enter safe mode next time it is started.
- The code is fixed on the submission during installation, and updates must be reviewed and confirmed by the user.
- The web console does not load the plug-in interface by default. You must open and confirm on the plug-in page.

## Vendor Adapter

Plug-ins can connect an upstream API as a provider, and the community can access new model APIs without changing the Core. When the user adds a provider, there is an additional category of "plug-in provider", which then participates in routing, failover, statistics, and privacy checks like a normal provider.

```ts
export const meta = {
  apiVersion: 2,
  key: "acme",
  name: "Acme",
  version: "1.0.0",
  capabilities: ["provider"],
  providers: [
    {
      id: "acme",
      name: "Acme AI",
      baseUrl: "https://api.acme.example/v1",
      auth: "bearer",
      protocols: { "openai.chat": { stream: true } },
      convert: true,
      models: ["acme-1"],
    },
  ],
};
```

- `protocols` writes which protocols the plug-in connects to (Chat
  Completions, Responses, Messages, Gemini), each supports whole-segment reply (`sync`, supported by default) and streaming (`stream`). If the mode plug-in requested by the client is not supported, this provider will not be considered as a candidate.
- `convert: true`
  Let the gateway first use its own converter to convert other protocols into the protocol connected by the plug-in, and then convert it back when it comes back; it will not accept such requests if it is not written.
- `auth` How to write the gateway to send the key: `bearer`, `x-api-key`, `google`, `none` or
  `{ header: "X-Acme-Key" }`. The key is filled in by the user on the provider and cannot be seen by the plug-in.

hook:

| Hook | What to do |
|---------------------------------------- | --------------------------------------------------------------------------------------------------------------- |
| `buildRequest(ctx)` | Return to upstream request: `method`, `url` (path after base address, or address on the same host), `headers`, `body`, `stream` |
| `parseResponse(ctx, res)` | Whole paragraph reply: Return to `{ json }`, which is the reply of `ctx.protocol`, and the dosage is placed in the original position of the agreement |
| `parseStreamEvent(ctx, event, state)` | Streaming: Called once for each upstream event and return `{ events, state, done }` |
| `finishStream(ctx, state)` | Optional, resend the ending event when the stream ends, such as `[DONE]` |
| `parseError(ctx, res)` | Optional, convert upstream errors to `{ status, code, message, retryable }`; `retryable` determines whether failover is possible |

- `ctx.body` is the request body that was originally sent to the upstream after privacy check and modification before forwarding. Use
  The format of `ctx.protocol`; `ctx.settings` is the setting of the plug-in.
- The gateway is responsible for HTTP, outbound proxies, timeouts, failover and SSE framing on both sides: upstream SSE or one JSON per line handed over one by one
  `parseStreamEvent`; the event returned by the plug-in is written as SSE, `data`
  If it is a string, write it as it is, and write the rest as JSON.
- Requests can only be sent to the host where the provider address is located; the credential header set by the plug-in and `X-AstrLink-*`
  All headers are removed and AstrLink will not be recognized by the upstream.
- Privacy restoration, pricing (the plug-in only reports usage according to the agreement) and request recording are completed by the gateway as usual.
- When getting the model, the `ctx.purpose` received by `buildRequest` is
  `models`: Return list request, `parseResponse` returns `{ models }`; returns `null`
  Indicates that it is not supported and the user manually fills in the model.
- If the stream is declared, it must be exported
  `parseStreamEvent`; Unused adaptation hooks were exported and the plug-in refused to be loaded.
- Time limit: 1 second (up to 5 seconds) for construction and parsing, 50 milliseconds (up to 1 second) for each streaming event; timeout or error will be handled as an upstream failure, and failover is possible.

## new-api task plugin

AstrLink can also run [new-api](https://github.com/QuantumNous/new-api)
Task plug-in (v1), access video, picture and music generation. Plug-ins in the new-api official plug-in market can be installed without modification.- A task plug-in is a `plugin.js`: exporting `meta` and a set of synchronization hooks cannot
  `import`. There is only it in the directory, no `package.json`, and `buildSubmitRequest` is exported
  When , AstrLink treats it as a task plug-in: installed as is, without building, the sha256 of the file is consistent with that listed in the market.
- The task plug-in is loaded and run by the same set of code of new-api, and the checking rules and behaviors are consistent with new-api: None
  `astrlink.*` and Node modules, with new-api
  `utils` (JSON, Base64, Hash, HMAC, JWT, RS256 Signature, Volcano Engine Signature and
  `utils.fetch`) and only `console.log`
  `console`. There are still upper limits on time, memory and input size.
- The plug-in only performs data conversion: selecting providers, sending requests, saving tasks, querying progress and downloading results are all completed by the gateway. Requests constructed by the plug-in can only be sent to the provider's address and the host declared by the plug-in, and the key is added by the gateway.
- The plug-in page puts task plug-ins and supplier adapters together in the "Supplier" group.

### Install task plug-in

- Please read the official market on the plug-in page "Plug-in Market"
  `index.json`, it can also be changed to the address of other markets. Reading the raw address does not account for the number of GitHub interfaces.
- Check the sha256 check file according to the market listing before installation, and then check the list and export according to v1 rules.
- The market index indicates which parts of the plug-in are included (`task`, `provider`, `transform`). All three parts can be installed; only the part where AstrLink is not running is marked "incompatible" and cannot be installed.
- You can also paste a single `plugin.js` on GitHub in "Install Plug-in"
  Links; links in the official plug-in repository are recognized as market installations and are subject to the same verification.
- The icon of the plug-in (`iconFile`, `icon.svg` next to it or
  `icon.png`, use the LobeHub icon written in the list) and update instructions (`CHANGELOG.md`
  and translations in each language). Updates, rollbacks and uninstalls are the same as for other plugins.

### Provider of task plug-ins

After enabling the plug-in, add the provider on the provider page and select it in the "Plug-ins" group:

- The address defaults to `baseUrl` declared by the plug-in; the model is the model declared by the plug-in, which can be added or deleted.
- Fill in the upstream API Key for the key. Plugins that use service accounts (such as Vertex
  AI) paste the service account JSON, and the gateway exchanges it for the access token and does not hand it to the plug-in.
- When the plug-in supports it, you can open "The upstream is another New
  "API Gateway": Fill in the address of the gateway with the same plug-in installed, and fill in its token as the key.
- Which interfaces the provider connects to is determined by the plug-in, the gateway is automatically set, and there is no "entry protocol" in the editor.

### How to call the client

Like other interfaces with AstrLink access token:

| Interface | What to do |
| ---------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------ |
| `POST /v1/videos`, `GET /v1/videos/{id}`, `GET /v1/videos/{id}/content`, `POST /v1/videos/{id}/remix` | OpenAI’s video interface: create, query, download and recreate |
| `POST /v1/images/generations`, `POST /v1/images/edits` | OpenAI picture interface, return once after the task is completed, wait up to 10 minutes |
| `POST /v1/responses`, `GET /v1/responses/{id}` | Streaming, synchronization and background (`background: true`) usage of Responses interface |
| The native interface declared by the plug-in | The manufacturer's own request format and path, the same interface is also under `/{plug-in key}` |
| `POST /v1/tasks/{plugin key}`, `GET /v1/tasks/{id}`, `GET /v1/tasks/{id}/artifacts`, `GET /v1/tasks/{id}/artifacts/{key}/content` | Universal task interface |

- The model in the request determines which plug-in is processed; when there are multiple providers for the same model, it is selected according to provider routing. If an upstream error occurs during submission, it can failover.
- The native interface is the same as new-api, using the manufacturer's own path, such as Doubao's
  `POST /api/v3/contents/generations/tasks`, also in `/doubao/api/v3/...`
  Provided below; the first segment of the path is already the plug-in key or its prefix (Alibaba Lian’s
  `/ali/...`) no additional addition. The gateway’s own interface takes precedence: and `/v1/chat/completions`
  This type of native interface with the same path is only provided under `/{plugin key}`; `/v1/videos/{id}`
  This type of path with task ID only recognizes the task ID of the gateway, so `/v1/videos/text2video/{id}`
  Still a plug-in. `/v1/tasks`, `/plugins`, `/tools`, `/control`, `/console`, `/assets`, `/astrlink`
  It cannot be declared, and the plug-in key cannot be `api`, `v1`, `v1beta` or the first segment of these paths.
- Query the task ID of the interface in the path parameter. If the path does not exist, read the query parameter with the same name (such as MiniMax's
  `?task_id=`). Task submitted by native interface, `GET /v1/videos/{id}`
  Answered by the plug-in's own matching query interface.
- The parsing hook of the native interface is received
  `requestHeaders` (excluding header with credentials); query interface display hook received
  `ctx.artifacts`, 404 will be returned when `artifact_not_found` is thrown; the display hook can return
  `{ __status, __headers, __body }` Answer according to the manufacturer's own status code, the header can only be set to `Location`
  and `Retry-After`.
- `buildContentRequest` can return
  `contentPath`: The product is base64 in long task response JSON. After removing the gateway, press `mimeType`
  Download; if the task is not completed, 409 will be returned, and if there is no content, 410 will be returned.
- The tasks are stored in the database, and the gateway queries the progress one by one or in batches through plug-ins in the background. The result file is downloaded through the gateway: the download address returned to the client is
  `access` parameters can be downloaded without a token.
- The "Tasks" tab of the plug-in page lists recent tasks, completed tasks can be cleared, and the result files saved by the gateway are also deleted.
- The request record only records the submission, not the query and download. Task requests are not checked for privacy.

### Use cases

`astrlink plugin test` recognizes the use case format of new-api
`{name?, hook, member?, args, expected?, expectedError?}`, the same use case can be run on both sides:

```sh
astrlink plugin test plugin.js --fixture golden.json
````member` is a function in `native`, or a function of a certain protocol in `protocols`, such as
`openai_responses.decodeRequest`; `expected` requires equal results, `expectedError`
The request failed message contains this text. Run without writing `--fixture`
`tests/*.json`. `astrlink plugin check plugin.js` is checked according to the gateway loading method.

### Upgrading from an older version

The installed new-api plug-in does not need to be reinstalled. It will be reloaded according to the rules of new-api at next startup. Plug-ins that are ignored by the old version and not recognized by the new-api will fail to load at this time, and the reason will be displayed on the plug-in page. The following will fail:

- Plugin key exceeds 30 characters (older versions allowed 64).
- `usageSchema`, `usageExamples`, `usageProfiles`, `samples`
  Wrong writing; old versions are not checked and kept as is.
- There are duplicates in the list: `models` (case-insensitive), `channelTypes`, `upstreams`,
  `requiredCapabilities`, protocol `supports`, `submitResponseTypes`.
- There are unknown fields in the list, `routes` method, `taskIdParam`
  Or the logo is written incorrectly and declares a protocol that the plug-in does not implement.
- `allowedHosts`, `website`, `icon`, `baseUrl` and multilingual characters are written incorrectly.
- Used `async`, `await`, `import` or `export … from`.

Runtime changes:

- `console` Only `log`, calling `console.warn`, `info`, `error`, `debug` will cause an error.
- `utils.volcSignV4` only recognizes fields starting with capital letters, and will no longer default when `method` is not written.
  `POST`; The calculated signature when there are spaces in the query string is different from the old version.
- `base64` series functions will convert non-string parameters into strings and strictly verify them during decoding.
- The request header returned by the hook must be a string.
- The old version always passes `req.media`, which is an empty array when there is no file; now this member is not passed when there is no file.

The new upper limit of the new-api plug-in (AstrLink’s own format plug-in remains unchanged, still 64 MiB):

| items | upper limit |
| ------------------ | --------------------------------------------------------------- |
| `utils.fetch` | Request body 1 MiB; each response 4 MiB, total response per call 8 MiB |
| `utils.json.clone` | 4 MiB, 32 levels of nesting, 32,768 values |

##Host function

These functions are only available when AstrLink calls the hook; calling them at the top level of the module will throw
`TypeError`. In apiVersion 2, `astrlink.http.fetch`, `astrlink.store.*` and
`astrlink.meta.values` returns Promise, which requires `await`; other functions still return synchronously.

### `astrlink.http.fetch(request)` or `astrlink.http.fetch([request, …])`

- Can access any address, sent through the gateway's outbound proxy.
- Request to bring `credential: "<credential bit>"`
  When, AstrLink only writes it into the request header when the request is sent to the server bound to the credential, and the plug-in cannot read the value of the credential; plain text outside the local machine
  The `http://` server requires the user's separate consent to this address.
- The plug-in can be set by yourself `Authorization`, `Cookie`, `User-Agent`
  and other request headers; `Host`, `Content-Length`, `Connection`, these headers are determined by the transmission, and
  `Proxy-*` and `X-AstrLink-*` are removed by the gateway. The plug-in is not set `User-Agent`
  is not sent; does not follow redirects, 3xx is returned unchanged.
- The request body uses `json` (sent as `application/json`) or `body`, not both at the same time, `GET`
  Without request body, up to 64 MiB.
- Parallel execution when passing arrays, up to 8 at a time; each hook call of v1 can have a maximum of 16, and v2 can have a maximum of 32. You can use
  `Promise.all`
  Meanwhile wait. The default timeout for a single request is 10 seconds, and the maximum timeout is 30 seconds. The upper limit of the hook timeout will expire earlier. The time spent waiting for the network is not included in the script time.
- v2 also provides standard `fetch(url, init)` and `node:http(s)`, which access the network according to the same rules, and
  `astrlink.http.fetch` shares the budget of request count and network time; `fetch` returns the standard
  `Response`, the response body arrives by stream, `init.credential` specifies the credential bit, `init.timeoutMs`
  Is the timeout for a single request. When the request does not get a response, `fetch` rejects it as
  `TypeError`, the gateway rejects or fails according to its rules (see `error` below) in
  The reasons are given in `error.cause.code`.
- Response: `status` (0 when no response is received), `headers` (the first value of each header, the key is lowercase), `json`
  or `text` (up to 64 MiB), `took_ms`, and on error
  `error`: `denied` (credentials cannot be sent to this address), `timeout`, `network`, `too_large`, `budget`. The HTTP error code is returned as usual and does not count.
  `error`.

### Other functions

| Function | Description |
|--------------------------------------------- |---------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `astrlink.store.get/set/delete/keys(prefix?)` | Plug-in private key-value storage, stored in AstrLink settings; values are JSON, up to 64 KiB individually, and up to 1 MiB in total |
| `astrlink.config.get()` | Plug-in configuration, a JSON object, up to 64 KiB; a new copy is returned each time, and the plug-in cannot change it |
| `astrlink.request.info()` | The protocol, model, client and meta information of this request, excluding text and credentials; when not included in the request, it is `null` |
| `astrlink.meta.values(key, limit?)` | The usage of each attribute value registered by the plug-in itself: `value`, `sessions`, `lastUsedAt` (milliseconds, no value is 0), the most recently used one is first; `limit` is 1~200, the default is 50. Requires `request.read` |
| `astrlink.util.sha256(text)` | SHA-256 of text, lowercase hexadecimal |
| `astrlink.log(level, message)` | `debug`, `info`, or `warn`; maximum 20 per call, maximum 1 KiB each |
| `astrlink.clock.now()` | Current time, Unix milliseconds |
| `astrlink.clock.offset(at?)` | How many minutes ahead of UTC the gateway's time zone is at a certain moment (Unix milliseconds, default now). `Date` in the plug-in is calculated in UTC, and it is used to change it to the user's calendar when writing dates |

## Running restrictions

| Items | Limitations |
| -------- | -------------------------------------------------- |
| Script time | 5 seconds per call, not counting network, storage, and timers |
| Memory | 512 MiB of memory reserved during runtime, not counting what is lost during use |
| Return value | Up to 64 MiB, 4,194,304 values |
| Timer | v2 Each call can be up to 64 at the same time, and will be canceled when the call ends |
| Time upper limit | The upper limit of each expansion point, see "Extension Point" |
| Files | Data directory maximum 1 GiB; maximum 256 files open simultaneously |
| Dynamic code | `eval` and `new Function` compile up to 1 MiB of source code at a time |
| Built-in objects | One copy for each runtime, plug-ins can modify it without affecting other plug-ins |

When the limit is exceeded, the results of this call are discarded and the request proceeds as normal. The runtime that failed will not be used again, and a new one will be used next time it is called.

## View

The view returned by the hook is rendered by AstrLink using its own components. All text is displayed as plain text. Plug-ins cannot bring HTML, scripts and links.

| Block | Writing |
| -------- | ----------------------------------------------------------------------------------------------- |
| `kv` | `{ type: "kv", items: [{ label, value, mono? }] }` |
| `table` | `{ type: "table", columns: [...], rows: [[...], ...] }`, the cell is text or number |
| `badges` | `{ type: "badges", items: [{ text, tone? }] }`, `tone` is `ok`, `warn` or `error` |
| `text` | `{ type: "text", text }`, can wrap |

A view has a maximum of 32 blocks, 16
KiB; table maximum 200 rows, single text maximum 1024 characters. The excess will be truncated and marked as truncated; the unrecognized blocks will be discarded.

`record` is the hook's description of this request, which is displayed in the gateway swim lane of the request track:

- `title`: event name, such as "memory", up to 32 characters
- `status`: `ok`, `skipped` or `failed`
- `summary`: One line summary, up to 256 characters
- `view`: optional view
- `actions`: Optional buttons, up to 3: `id` (starting with lowercase letter, up to 32 characters), `label` (up to 16 characters), optional
  `confirm` (If you confirm before clicking, up to 300 characters)

When the user clicks the button, AstrLink calls
`onAction({ action, session, meta, language })`, `meta` are the bindings of this session (required
`request.read`). When `refresh: true` is returned, the next request of the session recalculates the resident block; `message`
Displayed to the user, up to 256 characters.

## Meta information

Metainformation is a custom attribute that tags a request, such as a project or environment. Attributes can be defined by yourself in "Settings → Meta Information", or by plug-ins.
`meta.metadata`
Register here. The attributes registered by the plug-in can only be set by the user and cannot be modified or deleted; the plug-in can only be deleted after it is removed.

Each request takes values in the following order, whichever is found first:

1. In the request header `X-AstrLink-Meta-<key>`, the underline in the key is written as a dash.
2. Session binding: the model replies or the user issues a single line
   `<tag>value</tag>`, the user's answer happens to be a certain value provided by the plug-in, manually set in the session details.
3. Workspace: When the session has no value yet, the last bound value of this directory is taken from the working directory in the client request and saved as session binding.
4. The default value of the access token is set in the "Token" details.

For example, the request header corresponding to the project is
`X-AstrLink-Meta-Project`. AstrLink will remove these request headers before forwarding. But don't write them into the client configuration submitted to the shared repository: if other people's requests do not go through the gateway, they will be sent to the upstream unchanged.

Values ​​that do not comply with the attribute verification rules are deemed to have no values, and a prompt is left in the request record. `none`
Is a reserved value, indicating that this request or session is not included. The plugin passes `turn.meta.<key>` in the hook
Read the value and source.

Session binding rules:

- The mark line should occupy a separate line. Remove the leading and trailing blanks and the entire line will be
  `<tag>value</tag>`; Code blocks that do not meet the verification rules are not counted, and the reason for being ignored will be stated in the request record. Only the first line of a reply is recognized.
- The mark of the model only takes effect when the session has no value, and will be used from the next request, this round of `observeTurn`
  Called with new values after the reply ends; the session already has values (including
  `none`), the model will only be recorded as ignored when it is output. The user sends a separate line of tags, which can be changed at any time and takes effect immediately. The message itself is not handed over to
  `prepareTurn` and `observeTurn`.
- When the session has no saved value (for example, the client changes the session), AstrLink will retrieve the binding according to the same rules in the client's replay history.
- When the value in the tag differs only from the existing value (bound by other sessions and provided by the plug-in to this session) by case, dash or underscore, it will be bound to the existing value and the original writing method will be written in the record.
- Values ​​that no one has used are marked as "new". Values ​​that do not comply with the validation rules but are consistent if changed to lowercase are bound as lowercase.
- Workspace:
  - AstrLink recognizes the working directory from the system prompt word and the first two user messages: Claude
    Code, OpenCode’s `Working directory:`, Codex’s `<cwd>`, Gemini
    CLI, Cline type `Current Working Directory`. If you don't recognize someone, ask as usual.
  - Only the fingerprint calculated using the device key and the last-level directory name of the directory path are saved, but the path is not saved.
  - When a session is bound by a tag or answer for the first time, write down "this directory → this value"; when changing the value in the session details, you can choose to have the directory change accordingly.
  - The plug-in can be turned off with `$workspace`.
- Session details on the "Request" page can be viewed, modified, and unbound. Dismissal will be saved as
  `none`, so the old tag in history will not get the binding back.

## On error

When a plug-in fails to compile, load or verify, only this plug-in is deactivated, and the plug-in page displays the reason and line number. Other plug-ins and requests are not affected. When the hook throws an error, times out, or exceeds memory, the result this time is discarded and processed according to the method in the "Extension Point" table, and the reason is stated in the request record.

If the same extension point fails 5 times within a minute, it will be blown for one minute: requests will no longer be handed over to it during this period. The "Development" tab of the plug-in page indicates when.

## Development and debugging

- The "Development" tab of the plug-in page contains real-time logs of the plug-in: `console`, `astrlink.log`, failed calls and call stacks.
- The same tab lists the time-consuming fractions and JS time of the last 256 calls of each hook.
- "Trial run" selects a hook, fills in the parameters and runs it once, without accessing the network or writing request records.
- A source map is generated when a multi-file project is built, and the call stack returns the line number of the TS source code when an error occurs.
- `astrlink plugin dev`
  The built development version is marked as "Development Version" in the plug-in list, and is automatically reloaded when the source code is changed.

### Test cases

`astrlink plugin test` runs `tests/*.json`
Use cases in . A file can be a use case, an array of use cases, or a file with `cases`
Object: Other fields in the object are settings shared by these use cases. Fields written by the use case itself shall prevail.| Field | Description |
| ----------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------- |
| `name`, `hook`, `args` | Use case name, hooks to be adjusted and parameters |
| `config` | Plug-in settings. All the capabilities applied by the plug-in are effective. `capabilities` in the old use case does not work after being read |
| `files` | File in the data directory before calling: path to text |
| `request` | Return value of `astrlink.request.info` |
| `store` | The value stored before calling |
| `now`, `timeZone` | Clock time (RFC 3339) and time zone (such as `America/New_York`), if not written, use the real time and local time zone |
| `metaValues` | `astrlink.meta.values` Value returned by attribute |
| `fetch` | Forged response, see below; the use case's own one is matched first, and then the one shared by the file is matched |
| `expect` | `result` requires the results to be equal, `match` requires inclusion; `error` requires failure; `store` is the value in the storage after the call; `files` is the file in the data directory after the call, `null` means not |

- Each item of `fetch` matches requests by `method` and `url` (by prefix when ending with `*`); wrote
  `body`, the JSON body of the request also contains these fields.
- Reply write `status`, `headers`, `json` or `text`; `error`
  Fail the request according to the host's method; `delayMs` delays the response, which also takes time for the request.
-Written by `times`
  An item is answered exactly this many times: subsequent requests are handed over to the next matching item, and the use case fails when the number of times is not enough. The same address fails first and then succeeds, and can only be requested once, all written like this.
- No answered request causes the use case to fail. Writing `null` in `expect.store` means there is no such key.