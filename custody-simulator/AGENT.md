# Project Instructions

## Purpose

This repository supports preparation for backend
engineering interviews at BIT.

The custody simulator is both a software engineering
project and a learning exercise.

Prioritize correctness, explainability, reliability,
security and maintainability.

## Development Workflow

- Present significant design decisions before implementation.
- Explain trade-offs and important changes.
- Do not introduce unrelated technologies or features.
- Do not silently change architecture or requirements.
- Prefer incremental, testable changes.

## Financial Correctness

- Never use floating-point values for asset balances.
- Validate amounts and prevent integer overflow.
- Preserve accounting invariants.
- Review concurrent operations for data races and TOCTOU.
- Never silently swallow errors.
- Consider failure atomicity and duplicate processing.

## Verification

For relevant Go changes, run:

- go test ./...
- go vet ./...
- go test -race ./...

Report actual results and any checks that could not run.

Passing tests does not automatically establish correctness.

## Documentation

At the end of each implementation milestone, update
the relevant project documentation with:

- Features completed
- Significant design decisions
- Files changed
- Test results
- Known limitations
- Remaining work

Do not mark unverified requirements as complete.

## Learning

Do not hide important complexity from the developer.
Explain unfamiliar concepts and identify decisions
the developer should be able to defend in an interview.


## Proposed Version

| Project version | Capability | Technology |
|---|---|---|
| v0.1 | Thread-safe in-memory accounts | Go, Mutex |
| v0.2 | Concurrent operation processing | Channels, worker pools |
| v0.3 | Expose operations through APIs | HTTP, REST, JSON |
| v0.4 | Persistent ledger | MySQL, transactions |
| v0.5 | Asynchronous events | Kafka |
| v0.6 | Reliability and recovery | Idempotency, retries, reconciliation |
| v0.7 | Simulated asset custody and signing | Cryptography |
| v1.0 | Integrated backend system | System design, testing, deployment |

## Actions after a version milestone is done

Remind the devloper to prompt this: ""Review my latest custody simulator implementation from GitHub. Check whether it satisfies the v0.1 requirements, particularly concurrency safety, integer overflow, accounting invariants and test completeness. Identify anything I should be able to explain during my interview.""

## Resposibility

| Responsibility | ChatGPT Project | Codex | You(Developer) |
|---|---|---|---|
| Learning roadmap | Lead | Assist | Learn |
| Requirements | Design | Validate feasibility | Approve |
| Architecture | Design and review | Inspect implementation | Understand |
| Implementation | Guide | Assist | Lead |
| Unit testing | Define scenarios | Generate and execute | Verify |
| Debugging | Explain concepts | Investigate locally | Understand fixes |
| Code review | Independent additional review | Local review | Final approval |
| Documentation | Establish standards | Maintain files | Verify |
| Interview preparation | Lead | Provide implementation context | Practise |

## Learning and Engineering Ownership

This project serves two objectives:
1. Build a functional digital asset custody simulator.
2. Prepare the developer for technical engineering interviews.

Implementation completion alone does not constitute
learning completion.

For every significant implementation:

Before implementation:
- Explain the problem being solved.
- Explain the proposed architecture.
- Discuss alternatives and trade-offs.
- Identify prerequisite concepts.
- Identify security and correctness requirements.

After implementation:
- Explain the execution flow end to end.
- Identify important files and functions.
- Explain design decisions and assumptions.
- Discuss failure scenarios and edge cases.
- Explain testing strategy and coverage gaps.
- Identify production-readiness limitations.

Knowledge assessment:
- Generate interview-style questions.
- Include unfamiliar scenarios requiring reasoning.
- Do not immediately provide the answers.
- Record knowledge gaps in WEAKNESSES.md.
- Update PROGRESS.md to distinguish implementation
  progress from demonstrated understanding.

Do not consider a feature educationally complete
until the developer can explain, defend, and reason
about its implementation independently.

Prioritize developer comprehension over feature
completion speed.