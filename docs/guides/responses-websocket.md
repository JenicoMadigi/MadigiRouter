# Using Responses via WebSocket

[Return to user guide](README.md)

Support Responses
The WebSocket client can establish a persistent connection with AstrLink, sending requests and receiving responses on the same connection one after another. Each round of requests will go through model selection, upstream credential processing, privacy detection and restoration, usage statistics, and request recording; the model name in the response will also be restored to the alias used by the client according to the configuration.

**A connection can only generate one response at a time, and it always uses the same API provider and the same model. **
When changing providers, models, or credentials, a new connection is required.

## Enable in provider

Open the API provider's edit page and adjust Responses in the connection settings.
WebSocket switch and save the form. The WebSocket icon in the provider list is only used to show capabilities and does not directly toggle settings.

| Provider type | Default value if not set separately |
| ---------- | ---------------------------------------- |
| Codex Subscriptions | On, include existing providers that have not saved this setting |
| Other Providers | Close |

Close settings that have been explicitly saved are retained. The WebSocket switch is independent of normal HTTP support.

Providers must also meet both of the following criteria: Enabled, Supports Streaming
`openai.responses`, and the protocol does not have local translation configured. Simply turning on the WebSocket switch is not enough to allow upstreams that don't support the protocol to handle requests.

## Connect to local gateway

The connection address is:

```text
ws://127.0.0.1:<inference port>/v1/responses
```

Please replace the port with the actual inference port shown by the AstrLink interface. The client should pass in the handshake request
The `Authorization` request header carries the local access token:

```http
Authorization: Bearer <AstrLink access token>
```

This entry allows browser origins (`Origin`), which still must provide access tokens via request headers, and do not accept query parameter tokens.

You need to use a client that can set request headers; the native WebSocket interface in the web page is not suitable for this connection method.

AstrLink uses the provider's own credentials to connect upstream and respects the gateway's outbound proxy settings. Local access tokens and client cookies are not forwarded to upstream.

## Send request and continue session

After a successful connection, send a JSON text message:

```json
{
  "type": "response.create",
  "model": "your-model",
  "input": "Hello",
  "store": false
}
```

Response events are also returned as JSON text messages. After waiting for this round to complete, you can send the next one in the same connection
`response.create`, with new input and referencing the previous round of responses via `previous_response_id`.

The client can also send `response.cancel` to cancel the generation. `generate: false`
Warmup requests and sequentially used `stream_id` are also forwarded to upstream.

### Concurrency and connection limits

- If you send a generation request before the previous round has ended, you will receive a 409 error event.
- Parallel responses within a connection are not currently supported, nor are instructions inserted during the generation process to change the output of this round.
- Each round rechecks whether local certifications and providers are still available. Revoking the access token or turning off the provider's WebSocket switch will prevent the next round of requests.
- After successfully completing a round, the upstream connection is retained pending subsequent requests.

## Disconnection, failure and request records

Handshake failures during connection establishment will follow existing retry and failover policies. Once a build request has been sent to the upstream, AstrLink will not automatically resend the request.

When the connection is lost, the upstream request is canceled. Interrupted or failed builds are logged as failures in the request log. When troubleshooting issues, you can
See the actual provider, model, and failure reason in **Request Log**.

Input messages follow the gateway's request body size setting; even if this is set to unlimited, WebSocket messages still have 128
Safe upper limit of MiB. A single upstream response event is also capped at 128 MiB.

## Client Integration Reference

WebSocket uses `GET /v1/responses`
Complete the protocol upgrade. Switch field in service configuration is optional boolean
`responses_websocket_enabled`, supports creation and update; explicitly pass in `false`
The default on behavior of Codex subscriptions can be overridden.

Compatible with the nested message format used by older clients, that is, placing request parameters in the `response` object:

```json
{
  "type": "response.create",
  "response": {
    "model": "your-model",
    "input": "Hello",
    "store": false
  }
}
```

HTTP-only `stream`, `stream_options`, and `background` fields are not forwarded to upstream.

For details of the agreement, see
[OpenAI WebSocket Mode Description] (https://developers.openai.com/api/docs/guides/websocket-mode), provider configuration fields see [Control Interface Definition] (../../contracts/control-api.openapi.yaml).