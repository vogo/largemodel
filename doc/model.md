# Canonical Model Layer

The canonical layer turns provider-native clients into a stable model capability that can be reused without an agent framework.

## Contract and call path

`schema` owns provider-neutral messages, content parts, tool definitions/results, usage, events and streams. `model.Request` and `model.Response` carry those contracts through a `model.Caller`:

```text
schema.Message
    ↓
model middleware chain
    ↓
model/provider codec
    ↓
openai or anthropic native client
    ↓
model/provider codec
    ↓
model.Response / model.Stream
```

Every message records its protocol. A codec rejects protocol mismatch instead of silently converting a message written for another wire shape. Provider-specific request extensions stay namespaced at the provider boundary.

## Construction

- `model.NewCaller(endpoint)` constructs the common single-endpoint case and assigns the default alias when omitted.
- `model.BuildCaller(config)` constructs one or more same-protocol endpoints with an explicit selection strategy.
- `model.WrapCaller(backend)` adapts a caller-owned native backend without adding routing or health tracking.

`NewCaller` and `BuildCaller` return `model.ComposeCaller`, which exposes endpoint health through `EndpointStats`. Pools are not shared across concurrent agent executions; configure caller concurrency when the caller itself must serve concurrent calls.

## Routing and retry

`model/router` is the single owner of in-call retry, endpoint selection and health. A failed endpoint becomes unavailable after its retry budget is exhausted; after the recovery window it returns on probation for one real attempt. Authentication failures are not retried. Cross-protocol failover is not supported.

## Middleware

`model.Chain` and `model.DefaultChain` compose middleware around a Caller. Available middleware covers timeout, rate limiting, cache, budgets, debug, logging, metrics and context editing. Middleware sees canonical envelopes only and must preserve the wrapped Caller's protocol and optional capabilities.

Context editing can elide old or stale tool results and externalize oversized results through injected interfaces. It depends on `schema.ResourceTracker`, not on a tool framework.

## Capabilities and structured output

Capability declarations are endpoint/model facts, never guesses from a model name or URL. Strict capability requirements fail closed before backend invocation when support is unknown or unavailable.

`model/structured.Call[T]` decodes a non-streaming response into `T`, optionally validates its JSON Schema and may perform explicitly configured content-repair attempts. Content repair is separate from router transport retry.

## Ownership boundary

This module owns model access and governance. It does not own Agent loops, tool execution, memory, sessions, checkpoints or orchestration; those belong to consumers such as `github.com/vogo/vage`.
