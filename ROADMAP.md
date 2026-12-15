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

The [Stage 1C verification suite](custody-simulator/STAGE-1C.md) checks financial integrity under contention, mixed requests and overflow. Tests, vet and race detection passed across the root Go module. Stage 1D is the independent architecture and implementation review. v0.1 remains in progress.

The Secure Digital Asset Custody Simulator remains the overarching project. Future work should connect concurrency, backend engineering, distributed systems, cryptography and financial infrastructure engineering back to that project.

Teaching principles:

- Compare Go with Python by default.
- Teach from first principles using small practical exercises and output prediction.
- Prioritize engineering reasoning and invariant-based testing over memorization.
- Treat AI-generated code as requiring independent correctness and security review.
