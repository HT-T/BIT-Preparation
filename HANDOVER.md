# Learning Handover

## Background
Computer Engineering graduate with professional backend development experience.

## Mentoring approach
- Teach from first principles.
- Use Python comparisons by default because the learner is more familiar with Python than Java.
- Accelerate through demonstrated knowledge.
- Prioritize independent reasoning and implementation.
- Assess understanding through practical exercises.
- Challenge misconceptions and engineering decisions.
- Use output prediction and small practical exercises.
- Allow self-verification for straightforward exercises, while distinguishing it from independent review.

## Current position
As of 2026-12-16, the developer has completed lessons 1 through 8B and subsequent exercises on goroutines, synchronization and race detection.

Practical work includes hashing and Unicode exercises, a miniature financial ledger, validated deposit and withdrawal operations, batch processing, interface-based design and table-driven tests. The latest table-driven tests executed successfully, but not every exercise has been independently verified by the learner.

The [Stage 1B ledger](custody-simulator/STAGE-1B.md) adds transfers, transaction history and total holdings to the original account operations. One lock protects both balances and history. Tests, vet and race detection passed across the root Go module. See [PROGRESS.md](PROGRESS.md) for the Windows toolchain and verification record.

The [Stage 1C suite](custody-simulator/STAGE-1C.md) checks seven contention and accounting scenarios without changing production code. The default mixed workload uses seed `20261216`. Reproduce the requests with `LEDGER_STRESS_SEED` and capture Go's shuffle seed separately. Compare history with balances after all writers finish because separate reads can observe different states.

The developer correctly identified the reconciliation outcomes for an excess debit, conservation under an internal fee and the atomicity risk of releasing the lock before recording a transaction. Next, ask them to explain the fee arithmetic and trace a failing interleaving independently. Use the [interview scenarios](custody-simulator/STAGE-1C.md#interview-practice) for further practice. Stage 1D remains the independent architecture and implementation review. v0.1 remains in progress.

The Secure Digital Asset Custody Simulator remains the overarching practical learning project.

Current development environment: Windows, VS Code, Codex, Git and Go.

Current weaknesses: Go loop and formatting syntax fluency; financial arithmetic, overflow protection and rounding; HMAC, digital signatures and replay protection; advanced interface design; independent security and correctness review of AI-generated software; integration testing; and concurrency testing.

## Continuity
Read ROADMAP.md, PROGRESS.md and WEAKNESSES.md before resuming.
