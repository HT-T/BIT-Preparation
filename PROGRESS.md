# Learning Progress

## 2026-12-11 - Day 1

### Diagnostic assessment
Score: 4.5/5

- Binary and hexadecimal: Level 3 (provisional)
- Integer representation: Level 3 (provisional)
- Byte encoding: Level 2 (provisional)
- Hashing intuition: Level 2 (provisional)

### Development environment
- Windows
- Git 2.52.0.windows.1
- VS Code
- Codex
- Go installation pending

### Next steps
- Install Go
- Cryptographic hashing fundamentals
- Go syntax and types
- Implement SHA-256 CLI

## 2026-12-14 - Technical learning checkpoint

### Completed lessons

- Lesson 1: Binary, hexadecimal and byte representation.
- Lesson 2: Cryptographic hashing, including preimage resistance, second preimage resistance, collision resistance, the birthday paradox and canonicalization.
- Lesson 3: Go variables, static typing, numeric types, Unicode and formatting.
- Lesson 4A: Arrays, slices and value semantics.
- Lesson 4B: Slice descriptors, capacity, append, reallocation and memory sharing.
- Lesson 4C: Maps, comparable keys, nil maps and hash table complexity.
- Lesson 5A: Functions, multiple return values and argument passing.
- Lesson 5B: Pointers, dereferencing and pointer reassignment.
- Lesson 5C: Error handling, validation and error propagation.
- Lesson 5D: Control flow, range, loops and variable scope.
- Lesson 6: Structs, methods, pointer receivers and constructors.
- Lesson 7: Interfaces, method sets, dependency injection and testability.
- Lesson 8A: Packages, modules, encapsulation and unit testing.
- Lesson 8B: Table-driven tests, test helpers, test doubles, coverage and AI-assisted code review.

### Practical progress

Developed and worked through:

- A SHA-256 hashing exercise.
- A Unicode inspection program.
- A miniature financial ledger.
- Validated deposit and withdrawal functions.
- A batch withdrawal processor.
- A struct-based ledger.
- An interface-based batch processor.
- Table-driven unit tests, including boundary cases and tests that verify rejected operations do not mutate ledger state.

The latest table-driven tests executed successfully. Some implementations were reviewed directly in ChatGPT, while others were self-verified; not every exercise has been independently verified by the learner.

### Corrected misconceptions

- Python is dynamically typed, not weakly typed.
- Go passes all arguments by value, including pointers, map values and slice descriptors.
- A slice descriptor contains a pointer, length and capacity.
- `append` may reuse existing storage or allocate a new underlying array.
- Hash map lookup is expected O(1), not guaranteed worst-case O(1).
- Repeated dynamic-array append has amortized O(1) complexity per element.
- Floating-point arithmetic is unsuitable for exact financial ledger balances.
- Returning an error does not undo previous state mutations.
- Stopping a batch does not independently guarantee atomicity.
- Package-level unexported identifiers are accessible within the same package.
- Statement coverage does not guarantee correctness.
- AI-generated implementations and tests require independent engineering verification.

### Current assessment

Go fundamentals are progressing from syntax recognition toward practical implementation. The learner can reason about state changes, error paths, package visibility and test isolation, but should continue building fluency with Go loop and formatting syntax and with independent review of generated code.

### Next lesson

Lesson 9: Goroutines and concurrency. Begin with processes versus threads versus goroutines, concurrency versus parallelism, goroutine execution and synchronization. Progress to `WaitGroup`, mutexes, race conditions, channels, deadlocks, context cancellation and thread-safe ledger design.
