# BEAM (Erlang / Elixir / Gleam)

Pick one primary language to go deep on, and learn the shared BEAM model once.

- **Erlang:** closest to raw OTP, telecom/infra OSS, minimal syntax.
- **Elixir:** largest job market and web/service ecosystem (Phoenix, LiveView).
- **Gleam:** static type safety on the BEAM with simple FP syntax; great bridge from Rust/OCaml.

## Core BEAM interview topics

- Lightweight processes, isolated heaps, per-process GC, message passing (copy semantics).
- Actor model: `spawn`, `send`, `receive`, selective receive, links vs monitors.
- OTP behaviors: `GenServer`, `Supervisor` (restart strategies), `Application`.
- Fault tolerance ("let it crash"), supervision trees, backpressure.
- Immutability, pattern matching, tail call optimization, binaries/ETS basics.
- Interop: calling Erlang/Elixir/Gleam modules from one another on the BEAM.

## Drills

- [ ] Key-value store process with timeouts and crash recovery under a supervisor.
- [ ] Bounded worker pool / backpressure queue using OTP (or Gleam OTP).
- [ ] Rate limiter or pub-sub registry using processes (compare with ETS).
- [ ] Build the same tiny ping-pong / mailbox example in your chosen language and inspect process failure behavior.

## Hindi (Roman)

BEAM model ek baar achhe se samjho — Erlang (raw OTP), Elixir (job market aur Phoenix), aur Gleam (static types BEAM pe) teeno isi pe chalte hain. Main topics: lightweight processes, isolated heaps, message passing, links vs monitors, `GenServer`, `Supervisor`, "let it crash", aur ETS.
