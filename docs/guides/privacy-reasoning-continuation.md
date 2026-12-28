# How privacy detection handles reflection and resuming data transfer

<!-- markdownlint-configure-file { "MD013": { "tables": false } } -->

[Return to user manual](README.md)

Some models return signed or encrypted inference and resumption data in the response. The client sends back these contents in the next round of requests, so that the upstream can continue the previous inference. They belong to the protocol status and are not ordinary chat text; even if only a few characters are changed, it may cause
`invalid_encrypted_content` or signature verification failed.

AstrLink identifies where this data resides in supported protocols and excludes it before privacy detection, leaving it forwarded unchanged. This processing takes effect automatically and is applicable to built-in rules, custom rules and local privacy models. It is also applicable to the three actions of reminder, interception and desensitization.

## What content will be retained

| AGREEMENT | CONTENTS RESERVED AS IS |
| ------------------------------------ | -------------------------------------------------------------------------------- |
| OpenAI Responses / Responses Compact | Inference, context compression, and encrypted resume content in supported tool results |
| Anthropic Messages | Thought signatures, complete thought text with non-empty signatures, and data in hidden thought blocks |
| Gemini Generate Content | Thought signature in model response fragment |
| Chat Completions compatible formats | Supported Anthropic think blocks, OpenRouter inference signatures and ciphertext, Gemini tool call signatures |

Anthropic requires that signed think blocks be complete and unmodified. Therefore, the reflection text will be retained together with the signature; retaining only the signature and modifying the reflection text may also cause the upstream to return 400.

Inferred text with non-null signatures in OpenRouter-compatible formats is also preserved intact.

## What content will still be detected

Ordinary user messages, assistant answers, tool parameters, and tool results are still within the detection range. Inference text without signatures, summaries of Responses and OpenRouter, and plain text in Gemini response fragments will also continue to be detected.

The identification is based on the position, role and type in the protocol structure, rather than just looking at the field name or text content. For example:

- Paste in user messages
  `{"type":"reasoning","encrypted_content":"..."}` will not let this text skip detection.
- Ordinary tool parameters even if they are named `signature`, `data`, `thoughtSignature` or
  `encrypted_content`, its value will still be detected.
- The exact same string as the signature will still be detected if it appears in normal body text.
- Objects with mismatched roles, levels or types, and the use of `{"0": ...}`
  Structures pretending to be arrays will not be treated as protected resumable data.

These rules take effect according to the protocol structure, and there is no need to configure a whitelist for each manufacturer. The same treatment applies when other providers use the same supported structure.

## When encountering a continuation or signing error

If the client prompts
`invalid_encrypted_content`, the signature is invalid, or an error is reported during the second round of requests, you can check first:

1. Whether the client has completely returned the thinking block or encrypted resumption data required by the upstream.
2. Whether the intermediate proxy, protocol conversion or client deletes or rewrites these fields.
3. Whether the current request uses the protocol structure listed below. Other structures cannot be assumed to be supported.

When you need to locate the failure stage, you can request records in **
View upstream errors in . For connections that rely on the status of the original provider, the actual provider used should also be checked, see [Session Binding Guide](provider-stickiness.md).

AstrLink does not hold the upstream signing key and cannot verify the authenticity of the signature. Keeping it as it is only means not to modify the data at the protocol location, and the final validity is still verified by the upstream.

## Protocol field reference

The following information is for verification during client or gateway integration. The array must be an actual JSON array, and the roles, types, and field positions need to match.| Inbound protocol | Structural location | Fields left as is |
| ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Responses / Responses Compact | `input[]`, `type` is `reasoning`, `compaction` or compatible `compaction_summary`; no `role` or `role` is `assistant` | `encrypted_content` |
| Responses / Responses Compact | `output[]` of `function_call_output` / `custom_tool_call_output` in `input[]`; no `role` or `assistant` in the outer layer, `type` of the output fragment is `encrypted_content` | `encrypted_content` of the fragment |
| Anthropic Messages | `content[]` of `assistant` message in `messages[]`, `thinking` | `signature` in `type`, and `thinking` text corresponding to non-empty signature |
| Anthropic Messages | In the same position, `type` is `redacted_thinking` | `data` |
| Gemini Generate Content | `parts[]` | `thoughtSignature` or SDK field `thought_signature` for `model` message in `contents[]` |
| Chat Completions compatible with Anthropic | `assistant` messages for `content[]` or LiteLLM `thinking_blocks[]` | Same fields as Anthropic `thinking` / `redacted_thinking` |
| Chat Completions compatible with OpenRouter | `assistant` messages for `reasoning_details[]`, `type` for `reasoning.encrypted` | `data` |
| Chat Completions compatible with OpenRouter | In the same location, `type` is `reasoning.text` | `signature`, and the non-null signature corresponding to `text` |
| Chat Completions are compatible with Gemini | `assistant` for `tool_calls[]` messages, `type` for `function` |

There are currently no Gemini Interactions, Bedrock
Independent inbound protocols like Converse. Other structures and fields added by manufacturers in the future are not within the scope of the above support.

## Relevant protocol information

- [OpenAI Inference Description](https://developers.openai.com/api/docs/guides/reasoning): How encrypted inference content is used in subsequent calls.
- [Anthropic Thought Block Retention Requirements] (https://platform.claude.com/docs/en/build-with-claude/thinking#preserving-thinking-blocks): Completely return the Thought Block, signature and hidden thought data.
- [Google Think Signature Instructions](https://ai.google.dev/gemini-api/docs/thinking#signatures): Signature and subsequent postback requirements in the response fragment.
- [Google Gen AI Python types][google-genai-types]: `thought_signature` in SDK
  field.
- [Google ADK Compatible Implementation](https://github.com/google/adk-python/blob/main/src/google/adk/models/lite_llm.py): Chat
  Completions signature and reflection blocks in compatible formats.
- [OpenRouter inference details](https://openrouter.ai/docs/guides/best-practices/reasoning-tokens): `reasoning.encrypted`
  and `reasoning.text` definition.

[google-genai-types]:
  https://github.com/googleapis/python-genai/blob/main/google/genai/types.py