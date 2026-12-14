# Knowledge Gaps

## 2026-12-11

- Distinguish numeric values, raw bytes and encoded strings precisely.
- Understand cryptographic hash properties beyond basic intuition.
- Go proficiency not yet assessed.

## 2026-12-14

The earlier gaps have been addressed through lessons and exercises, but should continue to be checked in unfamiliar scenarios.

- Go loop and formatting syntax fluency.
- Financial arithmetic, overflow protection and rounding.
- HMAC, digital signatures and replay protection.
- More advanced interface design.
- Independent security and correctness review of AI-generated software.
- Integration testing and concurrency testing.

Important ongoing reasoning risks:

- Error returns do not roll back state mutations.
- Stopping a batch does not by itself make the batch atomic.
- Statement coverage does not prove correctness.
- AI-generated code and AI-generated tests may share the same misunderstanding of a requirement.
