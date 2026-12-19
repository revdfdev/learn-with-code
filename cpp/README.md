# C++

## Interview topics

- Value categories (lvalue, rvalue, xvalue), move semantics, perfect forwarding, copy/move elision.
- RAII, Rule of 0/3/5, smart pointers (`unique_ptr`, `shared_ptr`, `weak_ptr`), ownership.
- Memory layout, stack vs heap, padding/alignment, cache locality, undefined behavior.
- Virtual dispatch vs templates/concepts, compile-time polymorphism, SFINAE/concepts basics.
- Containers and complexity (`vector`, `deque`, `unordered_map`, `map`, iterator invalidation).
- Concurrency: `std::thread`, `std::mutex`, `std::condition_variable`, `std::atomic`, memory ordering basics.
- Tooling: CMake, AddressSanitizer / UndefinedBehaviorSanitizer / ThreadSanitizer.

## Drills

- [ ] Implement a minimal `unique_ptr` and `vector` (handling exception safety and moves).
- [ ] Thread-safe bounded ring buffer with condition variables.
- [ ] Build and run tests under `-fsanitize=address,undefined` and `-fsanitize=thread`.
- [ ] Profile or inspect assembly for a small hot loop (Compiler Explorer or `objdump`).

## Check commands

```bash
cmake -B build -DCMAKE_BUILD_TYPE=Debug
cmake --build build
ctest --test-dir build --output-on-failure
```

## Hindi (Roman)

C++ interview prep ke main topics: value categories aur move semantics, RAII aur Rule of 0/3/5, smart pointers, memory layout/alignment/UB, virtual dispatch vs templates/concepts, containers aur iterator invalidation, concurrency/atomics, aur ASan/UBSan/TSan sanitizers.
