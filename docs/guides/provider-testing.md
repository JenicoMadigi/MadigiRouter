# Test API providers and models

<!-- markdownlint-configure-file { "MD013": { "tables": false } } -->

[Return to user guide](README.md)

Provider testing can confirm that addresses, credentials, models, and protocols are available, and see actual responses and elapsed time.

**The test will send real inference requests, which may consume provider credits. **
It uses that provider's saved configuration, only requests the selected provider, and does not automatically retry or switch to another provider. The test does not write normal request records, and local request usage statistics do not include this part of the consumption.

## Test a model

1. In the **API Providers** list, click the test tube icon to the right of the provider.
2. Select a configured model, or enter the model ID manually. You can also enter it directly when the model list has not been configured.
3. Select a test protocol and modify the prompt words and streaming response settings as needed. The default prompt word is `Reply with OK.`.
4. Click **Start Test** to view the reply, HTTP status and time taken.

In a wide window, the configuration is displayed on the left and the results are displayed on the right; in a narrow window, click **Test Configuration**
Modify parameters. Testing does not modify the model list, provider enablement status, or circuit breaker status. Disabled providers can also be tested to confirm connectivity is restored before enabling them again.

### Agreement and account requirements

Testing supports Responses, Chat Completions, Completions, Anthropic Messages and Gemini
Generate
Content, but only displays native or delegated protocols that this provider has configured. The ability to configure for native protocol translation does not appear in the test options.

Codex subscriptions must use streaming responses; both Codex and Claude subscriptions require logging in first. After modifying the address, credentials, or protocol, save it before testing.

## Batch test model

Switch to **Batch Model**
After that, you can search for and check multiple models, select all matches, or clear the selection. The first 100 configured models are selected by default, with a maximum of 100 tested per batch.

To temporarily test an unconfigured model, enter the model ID in the search box before adding it to this test. Temporarily added models are not written to the provider configuration.

In **Test Configuration**
The protocol, streaming response, prompt word and concurrency number can be set uniformly in the system. By default, 2 models are tested at the same time, which can be adjusted from 1 to 3.

During the testing process, the list will display the queuing, testing and completion status of each model, as well as the total delay of the first word and the complete time taken. Click
**View** opens detailed results for a model.

- **Stop follow-up**: Stop issuing queued requests; already issued requests will still be completed and the results will be retained.
- **Retry Failure**: After this round is completed, only the failed model will be retried, and the results of successful items will be retained.

After closing the test window, the results will not be retained.

## View reply and original response

The results area can be switched between **Preview/Original** and the current view can be copied.

| View | Display Content | Display Cap |
| ---- | --------------------------------------------------------------- | --------------- |
| Preview | Reply extracted from response, displaying paragraphs, lists, code blocks, and tables in Markdown | 4096 reply characters |
| Original text | Raw response body returned by upstream, preserving JSON or SSE event format | 65536 characters |

When the display limit is exceeded or the content is not fully received, the interface will prompt for truncation. Credentials in the original text are desensitized and do not contain response headers or the full original request. When parsing fails, you can also view the error text returned.

If Markdown parsing or rendering fails, the reply area will prompt and display the original text, and you can still close the window or retest. When the old version of the gateway does not support the original text, the interface will prompt you to update and restart the gateway.

## How to understand time-consuming

| Indicator | Meaning |
| ---------- | ------------------------------------------------------------------------------- |
| HTTP response | From sending the upstream request to receiving the response header, including connection, network transmission and server-side waiting, it is not equal to pure network delay |
| Waiting for the first word | From receiving the response header to the arrival of the first non-empty reply text |
| Total first word delay | Sum of HTTP response and first word wait, starting from the time the upstream request is sent |
| Complete time-consuming | From the beginning of the test to the end of response reading and verification, including local operations such as credential preparation |

The interface displays the elapsed time in seconds with two decimal places, such as `4.21 s`. Click **Time-consuming instructions**
These definitions can be viewed again.

First-word timing is only used for streaming responses, and heartbeats, empty events, and think pieces are ignored. The first word cannot be measured for non-streaming responses; stages that have not been reached or cannot be measured show a horizontal line. Even if subsequent failures occur, the measured stage time will be retained.

## Why HTTP 200 may still fail

HTTP 200 only means that the upstream returned a response, not necessarily that the generation was successful. The following situations will also be judged as test failures:

- The response contained an error object, or an HTML page was returned.
- There is no extractable text in the response.
- Streaming response is missing completion marker.

The test waits up to 60 seconds and reads up to 1
MiB response. When troubleshooting fails, please judge based on the cause of the failure and the original text. Do not just look at the HTTP status.

## Test via control interface

When integrating by yourself, you can call
`POST /control/v1/services/{service_id}/test`. This interface requires control plane authentication, which is different from the access token used by the client to call the inference interface.

Example of request body:

```json
{
  "protocol": "openai.chat",
  "model": "your-model-id",
  "stream": true,
  "prompt": "Reply with OK."
}
```

Failure of inference will also return the test result of HTTP 200, and you should read the
`ok`, `status_code`, `error_code` and
`message`. Errors in request format, protocol configuration, or service ID return the corresponding 4xx status. The time consumption in the interface retains millisecond precision.

For the complete definition, see [Control Interface Document](../../contracts/control-api.openapi.yaml).