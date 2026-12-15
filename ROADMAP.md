# Learning Roadmap

- [ ] Computing fundamentals
- [x] Go fundamentals
- [ ] Operating systems
- [ ] Networking
- [ ] Concurrency
- [ ] Backend engineering
- [ ] Distributed systems
- [ ] Cryptography
- [ ] Blockchain
- [ ] Financial infrastructure engineering

## Current checkpoint

As of 2026-12-16, the developer has completed Go fundamentals, unit testing, goroutines, synchronization and race detection exercises. The broader concurrency topic remains open.

The [custody simulator](custody-simulator/README.md) now has a Stage 1A in-memory ledger. Tests, vet and race detection passed across the root Go module. Review the lock boundaries and arithmetic guards before Stage 1B, which will cover transaction recording and the full financial invariants. v0.1 remains in progress.

The Secure Digital Asset Custody Simulator remains the overarching project. Future work should connect concurrency, backend engineering, distributed systems, cryptography and financial infrastructure engineering back to that project.

Teaching principles:

- Compare Go with Python by default.
- Teach from first principles using small practical exercises and output prediction.
- Prioritize engineering reasoning and invariant-based testing over memorization.
- Treat AI-generated code as requiring independent correctness and security review.
