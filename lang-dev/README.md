# Language Design & Implementation

Build one small language progressively. Pick an implementation language that reinforces an active interview track (OCaml, Rust, Go, or C++).

## Stages

1. **Lexer:** tokens, source spans (line/col), readable syntax errors.
2. **Parser:** recursive descent or Pratt parsing into a typed AST; precedence and error recovery.
3. **Tree-walk evaluator:** environments/scopes, closures, functions, recursion, runtime errors.
4. **Static type checker (optional):** type inference or bidirectional checking, clear mismatch diagnostics.
5. **Bytecode compiler & VM:** opcodes, constant pool, stack frames, jumps, basic disassembler.
6. **Runtime extras (pick one):** mark-and-sweep GC, tail-call optimization, or pattern matching.

## Starter design checklist

Before writing code, decide:
- Expression-oriented or statement-oriented?
- Static or dynamic typing?
- First-class functions / closures?
- Target runtime: interpreter, bytecode VM, or codegen (LLVM/C/Wasm)?

## Companion reading

- *Crafting Interpreters* (Robert Nystrom) — tree-walk interpreter + bytecode VM.
- *Writing an Interpreter in Go* / *Writing a Compiler in Go* (Thorsten Ball).
- *Programming Language Foundations* / Hindley-Milner papers (for OCaml/Rust/Gleam-style typing).

## Hindi (Roman)

Ek chhoti language step-by-step banao: lexer → parser → tree-walk evaluator → (optional) static type checker → bytecode compiler/VM → GC ya TCO. OCaml, Rust, Go, ya C++ me likhne se us language ki interview prep bhi saath me ho jati hai.
