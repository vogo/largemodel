# Architecture

`github.com/vogo/largemodel` is the shared home of large-model access. It contains lossless provider-native clients and a canonical application layer, with a one-way dependency from the canonical layer to the native layer.

Protocol details live in the provider documents; canonical behavior lives in [model.md](./model.md). Architectural decisions are indexed in [adr.md](./adr.md).

## 1. Two public layers

```text
application / agent framework
        │
        ├──▶ model ──▶ model/provider/openais ──▶ openai
        │      │
        │      ├─────▶ model/provider/anthropics ──▶ anthropic
        │      └─────▶ schema
        │
        ├──▶ schema
        ├──▶ openai
        └──▶ anthropic
```

The layers are alternatives at the application boundary, not replacements for one another:

- `openai` and `anthropic` expose each official protocol completely and independently.
- `schema` and `model` expose the common contract needed by frameworks and provider-neutral applications.

An application that needs an unmodelled vendor feature uses the native client. An application that needs routing, middleware or a stable cross-provider envelope uses `model.Caller`. It may use both surfaces in different parts of the same program.

## 2. Provider-native layer

Each provider package owns its client, options, wire types, SSE decoding, stream accumulation, usage and errors. The packages import neither each other nor the canonical layer.

A native client is a thin wrapper:

1. build one protocol request;
2. perform one HTTP request;
3. decode the response or stream losslessly.

It does not retry, route, cache, rate-limit, log or translate through a shared wire model. Open-string protocol values are passed through. Requests are not mutated. Unknown response shapes are retained as raw JSON where the protocol permits them.

Provider duplication is intentional when it protects protocol isolation. Both provider errors implement `interface { StatusCode() int }`, so consumers can match them structurally without a shared error type.

## 3. Canonical layer

`schema` is the lowest-level canonical contract. It depends only on the standard library and defines messages, content parts, tool calls/results, usage, events, streams, interrupts and resource access facts.

`model` builds on `schema` and owns:

- `Caller`, request/response envelopes and streaming;
- OpenAI Chat and Anthropic Messages codecs under `model/provider`;
- endpoint configuration, capability declarations and policy checks;
- middleware for cache, timeout, rate limiting, budgets, debug, logging, metrics and context editing;
- typed structured output under `model/structured`;
- same-protocol endpoint selection, retry, health and failover under `model/router`.

Provider-native types appear only at codec/backend boundaries. Canonical types never enter the native packages. A Caller is bound to one protocol; there is no cross-protocol pool or silent protocol conversion.

## 4. Dependency rules

1. `openai` and `anthropic` import neither each other nor `schema`/`model`.
2. `schema` imports only the standard library.
3. `model/provider/openais` may import `openai`; `model/provider/anthropics` may import `anthropic`; neither may import the other provider.
4. `model/router` depends on generic endpoint contracts and imports no native provider package.
5. The root package exports no behavior; it hosts module documentation and boundary guards.
6. Agent lifecycle, tools, memory, sessions and orchestration remain outside this module.

CI guard tests enforce these directions together with native wire-type round trips and provider error shape.

## 5. Repository layout

| Path | Responsibility |
|---|---|
| `openai/` | OpenAI Chat Completions and Responses native clients |
| `anthropic/` | Anthropic Messages native client |
| `schema/` | Canonical provider-neutral contracts |
| `model/` | Caller, codecs, middleware, structured output and resilience |
| `model/provider/` | Canonical/native protocol boundaries |
| `model/router/` | Same-protocol endpoint selection, retry and health |
| `integrations/` | Native provider integration examples and offline tests |

## 6. Maintenance

For an official provider API change, update the native wire/client code, its protocol document and its protocol change log together. Update canonical codecs only when the canonical surface maps the changed field.

For a canonical behavior change, update `schema`/`model`, [model.md](./model.md), tests and the release record together. Package-boundary changes require an ADR. Accepted ADRs are immutable; a reversed decision receives a new ADR and leaves the active index.
