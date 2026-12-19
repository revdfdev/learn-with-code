# Rust

## Interview topics

- Ownership, move vs copy, borrowing rules, and lifetime elision / explicit lifetimes.
- Enums, pattern matching, `Option` / `Result`, `?`, `thiserror` vs `anyhow`.
- Traits, static vs dynamic dispatch (`impl Trait` / generics vs `dyn Trait`), trait objects.
- Smart pointers (`Box`, `Rc`, `Arc`, `RefCell`, `Mutex`, `RwLock`) and interior mutability.
- Concurrency: `Send` and `Sync`, channels, async/await and Tokio cancellation pitfalls.
- Iterators, zero-cost abstractions, and when `unsafe` is justified (and its invariants).

## Drills

- [ ] LRU cache or arena allocator without `unsafe`.
- [ ] Multi-threaded work queue using `Arc`, `Mutex`/`Condvar`, or channels.
- [ ] CLI parser/processor with typed errors and unit tests.
- [ ] Benchmark and inspect allocations on a small string/byte parser.

## Check commands

```bash
cargo test
cargo clippy --all-targets -- -D warnings
cargo fmt --check
```

## Hindi (Roman)

Rust interview prep ke main topics: ownership, borrowing aur lifetimes, `Option`/`Result` aur error handling (`thiserror`/`anyhow`), traits (static vs dynamic dispatch), smart pointers (`Box`, `Rc`, `Arc`, `RefCell`, `Mutex`), `Send`/`Sync`, async/Tokio, aur `unsafe` ke invariants.
