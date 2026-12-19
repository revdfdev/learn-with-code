# OCaml

## Interview topics

- Algebraic data types (variants, records), exhaustive pattern matching, GADTs (overview).
- Immutability, higher-order functions, closures, currying, tail recursion.
- Type inference (Hindley-Milner basics), parametric polymorphism, polymorphic variants.
- Modules, signatures (`.mli`), functors, abstract types.
- Effects/exceptions vs `option`/`result`, Dune project layout, Opam workflow.
- Why OCaml shines for compilers, static analyzers, and theorem-adjacent tooling.

## Drills

- [ ] Implement persistent list/tree helpers with tail recursion and property tests.
- [ ] Build a module functor (e.g., generic `Set` or `Cache` parameterized by an ordering/hash module).
- [ ] Write an expression parser and evaluator (links directly into [`../lang-dev/`](../lang-dev/README.md)).
- [ ] Read a small OCaml OSS library or compiler pass.

## Check commands

```bash
dune build
dune runtest
```

## Hindi (Roman)

OCaml interview prep ke main topics: algebraic data types (variants/records), exhaustive pattern matching, immutability, tail recursion, Hindley-Milner type inference, modules/signatures (`.mli`), aur functors. Compilers aur static analyzers likhne ke liye OCaml bahut strong hai.
