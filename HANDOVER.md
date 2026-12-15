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

Next, explain why transaction IDs follow commit order and why tests use arbitrary precision for cumulative amounts. Stage 1C will expand mixed-workload stress testing. Compare history with balances after all writers finish because separate reads can observe different states. v0.1 remains in progress.

The Secure Digital Asset Custody Simulator remains the overarching practical learning project.

Current development environment: Windows, VS Code, Codex, Git and Go.

Current weaknesses: Go loop and formatting syntax fluency; financial arithmetic, overflow protection and rounding; HMAC, digital signatures and replay protection; advanced interface design; independent security and correctness review of AI-generated software; integration testing; and concurrency testing.

## Continuity
Read ROADMAP.md, PROGRESS.md and WEAKNESSES.md before resuming.
