# ADR 0003: Native and canonical model layers

Status: Accepted

## Context

The repository started as provider-native protocol clients only. Agent applications also need a stable provider-neutral message/event contract, codecs, middleware, structured output, capability negotiation and same-protocol endpoint resilience. Those capabilities previously lived under `vage/largemodel`, which made a general model access layer depend conceptually on an agent framework and split one model stack across two repositories.

ADR 0002 rejected any canonical public layer in this module. The repository's expanded scope intentionally reverses that decision while preserving its protocol-fidelity concerns.

## Decision

`github.com/vogo/largemodel` exposes two parallel layers:

1. `openai` and `anthropic` are complete provider-native clients. They import neither each other nor `schema`/`model`; one call produces one HTTP request.
2. `schema` and `model` form the canonical application layer. `schema` owns provider-neutral messages, events, usage and resource contracts. `model` owns Caller envelopes, provider codecs, middleware, structured output, same-protocol routing, retry, endpoint health and failover.

Translation occurs only in `model/provider`. The canonical layer does not constrain native wire types, and native clients do not depend on canonical types. Cross-protocol endpoint pools remain unsupported.

The model capability layer moves from `github.com/vogo/vage/largemodel` into `github.com/vogo/largemodel/model`. Its required canonical contracts move from `github.com/vogo/vage/schema` into `github.com/vogo/largemodel/schema`; `vage/schema` may remain a compatibility alias facade.

## Consequences

- Applications can choose full native fidelity or a reusable canonical Caller without pulling in the agent framework.
- `vage` becomes a consumer of the model stack and no longer owns provider codecs, retry, routing or model middleware.
- The module is no longer dependency-free as a whole; the native provider packages remain standard-library-only, while structured schema validation uses `github.com/google/jsonschema-go`.
- Provider isolation and wire round-trip guards remain mandatory.
- Canonical API compatibility becomes a release responsibility of this module.

## Supersedes

ADR 0002, "Provider-native clients are the only public interface."
