# AGENTS.md

## Project

`github.com/vogo/largemodel` owns large-model access at two explicit layers:

- provider-native clients: `openai` (Chat Completions + Responses) and `anthropic` (Messages);
- the canonical capability layer: `schema` plus `model` (Caller, codecs, middleware, structured output,
  routing, retry, endpoint health and failover).

Provider clients remain thin wrappers: one SDK call produces one HTTP request. Governance and
multi-backend behavior live only in `model`; agent lifecycle and orchestration remain in `vage`.

## Rules

- **Final-state documentation** — Documentation is a self-contained specification of the currently valid architecture decisions, rules, constraints, and stable workflows above implementation; update it only when those upper-level contracts change. It does not describe or cite code, explain why a change was made, or record development and transition history; code and comments do not cite documentation. Keep both sides independently coherent so they can be checked against each other.
- delete build binary after test
- current file only contains core api/model dispatching logic, and core rules, not add any other logic.
- code comment not ref documentation and develop phase number.
- remove deprecated features description from document and code comment.

## Design Principles

Four principles arbitrate every interface decision, in this order:

1. **Fidelity (协议保真性)** — a provider package expresses its official API completely and
   losslessly; no field is dropped, renamed or withheld because another vendor lacks it. Unmodelled
   response shapes are preserved verbatim as raw JSON.
2. **Isolation (隔离性)** — `openai` and `anthropic` import neither each other nor
   the root package; a vendor API change touches only that vendor's subpackage. The one escape hatch
   is `openai.ChatCompletionRequest.ExtraBody`, for private top-level parameters of
   OpenAI-*compatible* backends — additive only, collision with a modelled field is a marshal error.
3. **Layering (分层)** — `schema` and `model` may provide a provider-neutral application contract,
   but provider packages never import them. Native fidelity and canonical convenience are parallel
   public surfaces, connected only by codecs under `model/provider`.
4. **Customization (定制化)** — a provider owns its whole surface: client, wire types, SSE decoding,
   usage aggregation, errors, options. Capabilities are narrow method sets; a missing capability is a
   missing method (compile error), never a runtime error value.

**Native-layer neutrality test** — decides whether shared code may sit between provider packages:

> Provider packages may share only code that introduces no protocol-semantic type. Canonical
> request/response types and bidirectional mappings belong explicitly to `schema` and
> `model/provider`, never to a hidden helper imported by native providers.

Consequences that override the usual instincts:

- **Duplication between providers is intentional.** Timeout options, stream aggregation, SSE scanning
  and error parsing exist twice on purpose. "Removing duplication" is never a reason to create a
  cross-provider type.
- **Nothing is vendor-neutral by default.** Model names, finish/stop reasons, usage shapes and error
  bodies are protocol facts owned by their provider package.
- **Errors are matched structurally.** No shared error type: both `*HTTPError` types implement
  `interface { StatusCode() int }`, and consumers declare that interface locally for `errors.As`.

Guard tests in CI enforce the above (import boundaries, structural errors, wire-type round trips) —
run `make test` after touching package boundaries.

**Final-state alignment** when an official API changes: update implementation and only the documents
whose currently valid architecture decisions, rules, constraints, or stable workflows are affected.
Do not use product documentation as a change log. Accepted ADRs are immutable — supersede with a new
ADR and update the [ADR index](./doc/adr.md), never rewrite. The index holds only decisions in force;
a superseded document is deleted once nothing depends on it, its record staying in git history.

## Build

`make build` (license-check → format → lint → test), `make test` (coverage.out), `make lint`,
`make format`, `make license-check`.

## Where the design lives

**Read the relevant page before changing behavior** — this file does not restate the design.

| If you are touching… | Read | Code |
|---|---|---|
| Package boundaries and native/canonical layer separation | [doc/architecture.md](./doc/architecture.md) | `openai/`, `anthropic/`, `schema/`, `model/` |
| Canonical schema, Caller, middleware, codecs and routing | [doc/model.md](./doc/model.md) | `schema/`, `model/` |
| OpenAI Chat Completions: wire types, client, SSE, usage, errors, `ExtraBody` | [doc/openai/openai-chat-api.md](./doc/openai/openai-chat-api.md) | `openai/native.go`, `wire.go` |
| OpenAI Responses: wire types, typed SSE events, hosted tools | [doc/openai/openai-response-api.md](./doc/openai/openai-response-api.md) | `openai/responses*.go` |
| Anthropic Messages: wire types, client, SSE events, usage merging, prompt caching | [doc/anthropic/anthropic-message-api.md](./doc/anthropic/anthropic-message-api.md) | `anthropic/native.go`, `wire.go` |

Also: `integrations/` — integration tests and usage examples per provider.

## Official API References

- OpenAI Chat Completions — https://platform.openai.com/docs/api-reference/chat
- OpenAI Responses — https://platform.openai.com/docs/api-reference/responses
- Anthropic Messages — https://platform.claude.com/docs/en/api/messages
