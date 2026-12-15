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

## 2026-12-16 - Custody simulator Stage 1A

The developer completed goroutines, synchronization and race detection exercises. The simulator now supports account creation, balance queries, deposits and withdrawals. All amounts use `uint64` indivisible units. One ledger-wide `sync.RWMutex` keeps each validation and update together. Rejected operations leave existing balances unchanged.

### Files changed

- `custody-simulator/ledger/ledger.go` implements the public API, locking and arithmetic checks.
- `custody-simulator/ledger/errors.go` defines the six sentinel errors.
- `custody-simulator/ledger/ledger_test.go` tests the public API, including concurrent access and failure cases.
- [Simulator README](custody-simulator/README.md) documents the design and limitations. The root roadmap, progress log, handover and weaknesses reflect the new checkpoint.

### Initial verification from the repository root

| Command | Result |
|---|---|
| `go test ./...` | Failed (exit 1). The ledger passed. The existing Markdown fence in `exercises/go-functions/main.go` at line 15 prevents that package from building. |
| `go vet ./...` | Failed (exit 1) on the same syntax error. |
| `go test -race ./...` | Blocked (exit 2). The Windows environment has `CGO_ENABLED=0`. |
| `go test -race ./custody-simulator/ledger` with cgo enabled for the process | Blocked (exit 1). The configured C compiler `gcc` was missing from PATH. No race tests ran. |
| `go test -count=1 -cover ./custody-simulator/...` | Passed with 100% statement coverage. |
| `go vet ./custody-simulator/...` | Passed. |
| `go test -run Concurrent -count=100 '-cpu=1,2,4' ./custody-simulator/ledger` | Passed 100 repetitions at each of three GOMAXPROCS settings. |

### Follow-up verification on 2026-12-16

Fixed `exercises/go-functions/main.go` by implementing the missing pointer swap and replacing an unrelated Markdown block with inline expected outputs. Running `go run ./exercises/go-functions` printed 20 followed by 10.

Added WinLibs MinGW-w64 GCC 16.2.0 to the Windows user PATH. With the saved PATH, Go detected `CGO_ENABLED=1` automatically. Existing terminals and editors may need a restart to inherit the change.

| Command | Result |
|---|---|
| `go test ./...` | Passed across the root module. |
| `go vet ./...` | Passed. |
| `go test -race ./...` | Passed. A second run with `-count=1` also passed without using cached test results. |
| `go test -race -shuffle=on -count=10 ./custody-simulator/ledger` | Passed with no races reported. |

The race detector checks only the executions it observes. v0.1 is still in progress. Stage 1B will add transaction recording and the complete financial invariants.

## 2026-12-16 - Custody simulator Stage 1B

Implemented atomic internal transfers, ordered transaction recording, defensive history snapshots and checked aggregate holdings. The original Stage 1A API and tests remain intact.

### Files and decisions

- `custody-simulator/ledger/ledger.go` and `errors.go` add checked transfers, `ErrSameAccount` and a holdings scan. A single ledger-wide lock protects both account updates and transaction recording.
- `transaction.go` defines typed financial records. IDs follow append order within a ledger. History copies the records under a read lock.
- `transfer_test.go`, `transaction_test.go` and `invariants_test.go` verify rejection behavior, concurrent snapshots, conservation and replay. Tests use `math/big` to calculate cumulative amounts independently.
- Both READMEs, the [Stage 1B interview guide](custody-simulator/STAGE-1B.md), the roadmap, handover and review questions document this checkpoint. The Stage 1A guide retains the earlier design.

### Verification from the repository root

| Command | Result |
|---|---|
| `go test ./...` | Passed. |
| `go vet ./...` | Passed. |
| `go test -race ./...` | Passed with no races reported. |
| `go test -count=1 -cover ./custody-simulator/...` | Passed with 100% ledger statement coverage. |
| `go test -race -shuffle=on -count=25 '-cpu=1,2,4' -run Concurrent ./custody-simulator/ledger` | Passed 25 repetitions at each of three GOMAXPROCS settings. |

The ledger remains in memory. History grows with every successful financial operation. Neither coverage nor repeated execution proves all possible schedules correct. Stage 1C will expand mixed-workload stress testing. v0.1 remains in progress.

## 2026-12-16 - Custody simulator Stage 1C

Added [seven verification scenarios](custody-simulator/STAGE-1C.md#seven-scenarios) without changing the production code or public API. The 6,400-attempt workload produced 4,608 committed financial operations, 576 expected rejections and 1,216 successful reads. Including funding, the ledger contained 4,628 records. A separate 400-attempt workload checked aggregate overflow during concurrent activity.

**Implementation and verification:** The Stage 1C tests are implemented and the checks below passed.

**Learning progress.** In the first Stage 1C assessment, the developer correctly identified goroutine scheduling as a source of variation across seeded runs. They chose aggregate reconciliation for a wrong-recipient credit recorded against the same wrong account. Distinguishing the three checks still needs practice. Fee accounting, intermediate reads and replay with limited history remain open in [WEAKNESSES.md](WEAKNESSES.md).

**Follow-up assessment.** The developer identified the stale balance risk in checking funds before locking and correctly stopped recovery at a missing transaction ID. The deposit mismatch question exposed an ambiguity in the term “aggregate reconciliation”. Practise identifying whether the expected total comes from successful requests or recorded history.

**Latest assessment.** The developer correctly predicted all three reconciliation outcomes for a withdrawal recorded as 50 but debited as 60. They also recognized that an internal treasury fee preserves holdings and rejected a lock release between a balance update and its history append. Next, practise explaining the fee arithmetic and tracing a concrete interleaving that breaks replay.

### Files and decisions

- `custody-simulator/ledger/concurrency_test.go` adds bounded contention and live holdings tests. `transaction_test.go` now checks retained snapshots and caller edits under the concurrent scenario.
- `stress_test.go` generates requests before launch. Each worker owns its result slots. Seed `20261216` reproduces input generation while commit order can vary.
- `reconciliation_test.go` matches successful request counts by type, endpoints and amount, accounts for funding, computes net flows with arbitrary precision and reuses the Stage 1B replay helper.
- The [Stage 1C guide](custody-simulator/STAGE-1C.md), both READMEs, Stage 1B links, roadmap, handover and review questions reflect the new checkpoint.

### Verification from the repository root

Windows amd64, Go 1.27.5, cgo enabled with GCC 16.2.0. Elapsed times include Go command startup and build work. All commands exited successfully.

| Command | Elapsed | Result |
|---|---:|---|
| `go test ./...` | 1.89 s | Passed. |
| `go vet ./...` | 0.33 s | Passed. |
| `go test -race -count=1 ./...` | 4.65 s | Passed with no race reports. |
| `go test -count=1 -cover ./custody-simulator/...` | 2.30 s | Passed with 100% ledger statement coverage. |
| `go test -race -shuffle=on -count=10 '-cpu=1,2,4' -timeout=5m ./custody-simulator/ledger` | 8.50 s | Passed all 30 suite runs with the default workload included. |
| `go test -v -count=1 -run '^(TestConcurrentWithdrawalsAndTransfers\|TestMixedWorkload)$' ./custody-simulator/ledger` | 1.64 s | Demo passed. Six withdrawals and four transfers won this run. |
| `go test -race -v -count=1 -run '^TestMixedWorkload$' ./custody-simulator/ledger` with `LEDGER_STRESS_SEED=42` | 3.83 s | Both mixed workloads passed. |

No repeats were reduced. The checks cannot prove correctness across every schedule or identify which of two identical requests produced a particular record. Stage 1D remains the independent architecture and implementation review. v0.1 is in progress.
