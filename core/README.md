# MAR Core (`astrlink-core`)

Core is the Go gateway process of MAR (Madigi Router - AstrLink), which is responsible for connecting to upstream services, forwarding requests, executing routing and privacy policies, and recording usage. The desktop application automatically manages its startup, configuration, and exit. Internal binary and module paths retain upstream `astrlink` naming to maintain compatibility.

Please read [MAR Instructions for Use](../README.md) for daily use. The following commands are for development and integration use.

## Build and test

Requires Go 1.25.1 or newer. Execute from this directory:

```sh
go build -trimpath -o bin/astrlink-core ./cmd/astrlink-core
go build -trimpath -o bin/astrlink-mcp ./cmd/astrlink-mcp
ASTRLINK_CI_NO_REMOTE_MODELS=1 go test ./...
```

You can also use `make core-check` and `make core-race` in the repository root directory. For the complete development environment, see [Participate in Development](../CONTRIBUTING.md).

## Startup method

```sh
go run ./cmd/astrlink-core --help
```

When started without parameters, only basic health checks are provided, the service configuration in the desktop will not be automatically loaded, and it cannot be directly used for upstream inference. For practical use, it is recommended to run a desktop application that manages persistent data, credentials, and required workers.

The custom host needs to pass in both `--data-dir` and `--control-token-stdin`, and provide the control token for this startup through standard input. The control token is for the management interface and is different from the access token used by the client; do not put it in the command line parameters.

Commonly used parameters:

| Parameters | Purpose |
| --- | --- |
| `--inference-listen` | Native inference listening address, default `127.0.0.1:8317` |
| `--inference-port-fallback` | Use the free port when the specified port is occupied |
| `--max-request-body-mib` | The upper limit of the request body size, `0` means there is no local upper limit |
| `--outbound-proxy` | Select `environment`, `system` or `direct` proxy mode |
| `--privacy-worker` | Specify local privacy detection worker |
| `--classifier-worker` | Specify local route classification worker |

After a successful startup, the standard output will give a line of `ready` JSON, which contains the actual inference address and control address. Run diagnostics write to standard error.

## API and client

Inference interfaces include OpenAI Responses, Chat Completions, Anthropic Messages, and Gemini Generate Content. The service must enable a translation path supported by the corresponding protocol or configuration; the model must be available in the service model list or route.

Access the inference interface using a MAR access token. For the management interface definition, see [Control API](../contracts/control-api.openapi.yaml), and for the protocol capability structure, see [Protocol Capability Definition](../contracts/protocol-capabilities.schema.json).

`astrlink-mcp` provides request diagnosis capabilities for local tools that support MCP; for supporting instructions, see [Debugging Skills] (../agent-bundle/astrlink-debug/SKILL.md).

## Data and Privacy

Persistence mode saves the SQLite database, service configuration, and request records within the data directory. API keys are stored in a private credentials table; subscription authorization uses the system credentials store. Do not upload or share the application data directory as a normal log.

Privacy detection runs before the request is sent upstream and can use local rules or installed models. The request will be rejected when model detection fails. Body capture needs to be enabled separately; access tokens, upstream keys, and request bodies should be managed separately.

## License

Core's own source code adopts [Apache-2.0](../LICENSE). Dependencies on RelayKit use AGPL-3.0, and the terms of this dependency must also be followed when the distribution package is built and the corresponding network service is provided.