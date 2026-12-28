# Let the same session preferentially use the same API provider

[Return to user guide](README.md)

When multiple API providers can handle the same model, AstrLink can remember the last successfully used provider for a session and prioritize it on subsequent requests. This feature is called "session stickiness."

Bonding is a preference: if the original provider is retired, does not support the current model or protocol, or is in a circuit breaker state, AstrLink still handles requests with the current routing and failover settings.

## Enable and set expiration time

1. Open **Routing → Session Stickiness**.
2. Set **Preferential reuse of API providers for the same session**.
3. Adjust the idle expiration time as needed, and then click **Save Default Policy**.

This feature is enabled by default. The idle expiration time defaults to 60 minutes and can be set from 1 to 1440 minutes. It is reset after each request is successful. When this setting does not exist in the old configuration, it will also be treated as on; settings that have been explicitly saved as off will be retained.

**Recover and Retry → API Provider Switch**
is an independent setting. New workspaces are enabled by default, and existing workspaces retain their original values. When automatic switching is turned off, the bound provider will still be preferred, but other providers will not be tried if the request fails.

## When will the binding be established?

When a request is successful, AstrLink remembers the provider that actually fulfilled the request. Failed or canceled requests will not update the binding. Subsequent requests will give priority to the bound provider among the currently available candidates, and other candidates will maintain the original order; privacy, current limiting, and failover rules will still be in effect.

Session identification uses the same basis as request logging, including the client-supplied session ID, the returned tool or response ID, and the assistant text fingerprint. There is no need to enable conversation body capture or pass additional session stickiness parameters.

Bindings within the same session are also saved separately by the following scopes:

- **Local Access Token**: Bindings of different client tokens are isolated from each other.
- **Protocol Family**: Different protocols are bound separately, and Responses and Responses Compact share a protocol family.
- **Request Model**: Different models can be bound to different providers.

Therefore, a session may have multiple bindings at the same time. Chat with session recognition
Completions, Responses, Anthropic Messages and Gemini Generate
Content requests can establish bindings; model catalog requests and legacy Completions requests do not establish normal session bindings.

## View binding records

Enter **Request Record → Session Details → API Provider Binding** to view:

- Current preferred providers, models, protocols and validity periods.
- Binding establishment, reuse, misses, switches, protocol fixation and manual unlogging.
- The session identification basis corresponding to each record, and the request that can be jumped to view.

Records are displayed at 100 per page, and older records can be loaded. Real-time refresh will be paused when reading history. Click refresh to return to the latest record.

## Reselect provider

Click
**Reselecting the API provider** will clear all normal bindings for the current session at once. Request and binding history is still preserved, and executing requests are not interrupted.

The next request will re-select the provider according to the routing rules, so it is still possible to select the original one. Even if a request that has been started before the release is successful later, the old binding will not be restored; when a new request initiated after the release is successful, a new binding can be established.

### Why still use the original provider after cancellation?

Except that normal routing may select the same company again, the following two situations are subject to the protocol itself and take precedence over ordinary session preferences:

- Use `previous_response_id`'s Responses to continue the request.
- Responses WebSocket connections that have been established.

**Reselect API provider**
These protocols will not be unbound. When WebSocket needs to change provider or model, a new connection must be created. For details, see
[WebSocket Guide](responses-websocket.md).

## Save and retain range

Bindings and related records are saved locally and can still be read after restarting; whether to continue to be reused still depends on the expiration time and provider availability status. A maximum of 10,000 bindings and 50,000 binding events are retained, and old data will be purged when the capacity is exceeded.

The binding record only saves the local resource identification, time, action and reason, and does not additionally save the conversation text or the original protocol continuation identification. When the local database is unavailable, AstrLink falls back to normal routing.

## Control interface reference

In the development integration, the session stickiness setting inherits the field name `channel_stickiness`. The binding interface is
`/control/v1/request-sessions/{session_id}/channel-bindings`, requires control plane authentication:

- `GET`: Read bindings and history. When loading the next page, use the event ID from the end of the previous page as `before`
  parameters.
- `DELETE`: Unlock all normal bindings of the current session.

For the complete definition, see [Control Interface Document](../../contracts/control-api.openapi.yaml).