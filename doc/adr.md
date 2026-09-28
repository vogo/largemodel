# Architecture Decision Records

This index lists the architectural decisions that shape `largemodel`. ADRs record why a decision was made, its trade-offs, and its consequences; [architecture.md](./architecture.md) describes the resulting system as a whole.

Every ADR listed here is in force. Decisions that have been reversed or absorbed are not kept as documents — the record of what changed and when lives in git history and in the per-protocol change logs.

| ADR | Status | Decision |
|---|---|---|
| [0001](./adr/0001-keep-the-sdk-a-thin-wrapper.md) | Accepted | Keep the SDK a thin API wrapper |
| [0003](./adr/0003-native-and-canonical-model-layers.md) | Accepted | Keep provider-native and canonical model layers side by side |

[0001](./adr/0001-keep-the-sdk-a-thin-wrapper.md) sets the scope: request building, connection management and response decoding, with resilience and observability left to the caller. One SDK call is one HTTP request.

[0003](./adr/0003-native-and-canonical-model-layers.md) broadens the module: `openai` and `anthropic` remain complete, mutually independent native clients, while `schema` and `model` provide an explicit canonical application layer. Multi-backend routing, in-call retries and endpoint health live in `model`, not in `vage` or in the native clients.

## Adding an ADR

Create `doc/adr/NNNN-short-title.md` from this structure: title, status, context, decision, consequences, and references. ADRs are immutable after acceptance except for clarifications; a changed decision gets a new ADR that supersedes the old one, and the superseded document is removed once nothing in force depends on it.
