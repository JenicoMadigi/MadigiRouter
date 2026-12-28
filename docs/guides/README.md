# User Guide

Here we introduce the daily operations, functional behavior and common problems of MAR (Madigi Router - AstrLink). When using it for the first time, first follow ["Quick Start" on the home page] (../../README.md#Quick Start) to add the API provider, create an access token and connect the client.

## Access and testing

| Guide | When to read |
| --- | --- |
| [Access API and Coding Plan](pay-as-you-go-providers.md) | Select the account type, fill in the upstream address and key, configure the model and protocol |
| [Testing API providers and models](provider-testing.md) | Confirm whether the connection is available, test models in batches, view responses and time consumption |
| [Using Responses with WebSocket](responses-websocket.md) | Configure connections for WebSocket-enabled clients and understand continuation and concurrency limits |

## Routing and fees

| Guide | When to read |
| --- | --- |
| [Allow the same session to use the same API provider first](provider-stickiness.md) | Set session stickiness, view binding records, or reselect a provider |
| [Understanding unpriced calls and cost estimation] (billing-unpriced.md) | Understand why some calls have no amount, and under what circumstances they will be automatically compensated |

## Privacy Check

| Guide | When to read |
| --- | --- |
| [How privacy detection handles reflection and resume data](privacy-reasoning-continuation.md) | Understand which protocol data will be retained as is, and the detection range of ordinary text |

## Other documents

- [Desktop Settings](../../apps/desktop/README.md): Gateway port, system agent, window behavior, model installation and diagnostics.
- [Participate in development](../../CONTRIBUTING.md): Development environment, build and test.
- [Core Description](../../core/README.md): The startup method and parameters of the independent gateway process.
- [Control interface definition] (../../contracts/control-api.openapi.yaml): Management interface for development and integration.