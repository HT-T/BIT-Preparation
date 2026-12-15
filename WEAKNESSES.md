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

## 2026-12-16 - Stage 1A review questions

- How could two withdrawals both succeed if checking the balance and debiting it used separate critical sections, even if every map access was locked?
- Why does checking the remaining capacity before addition prevent unsigned wraparound? What happens at exactly `math.MaxUint64`?
- Why must a writer avoid calling `Balance` while holding the ledger write lock?
- What can a final balance assertion miss if the test ignores the number of successful withdrawals?
- Which accounting checks will require a transaction record in Stage 1B?

## 2026-12-16 - Stage 1B review questions

- Why must both sides of a transfer be validated before either balance changes, even with an exclusive lock?
- How can the aggregate overflow while every individual balance remains valid?
- Why can a correct snapshot from `History` disagree with a later call to `Balance` during concurrent writes?
- How would adding a mutable field to `Transaction` affect the safety of a shallow copy?
- How does an independent replay using `math/big` catch errors that a final balance or transaction count could miss?

## 2026-12-16 - Stage 1C review questions

The developer recognized scheduling uncertainty, distinguished all three checks in the excess-debit example and identified the atomicity gap in splitting a write across two lock acquisitions. The next practice goal is to defend the conclusions with arithmetic and a concrete sequence of events. Use the [Stage 1C scenarios](custody-simulator/STAGE-1C.md#interview-practice) for further practice.

- If an incorrect account receives a credit and history records the same incorrect account, which check detects it?
- When a recorded amount is wrong but the actual credit is correct, how does the source of the expected total affect the result of an aggregate check?
- How does a fee retained in a treasury account differ from one that leaves the ledger?
- Could every final balance be correct even though a reader observed a partial transfer?
- What starting state and transaction boundary would allow replay of only the latest 500 records?
- Why can two valid runs give Bob different balances when withdrawals compete with transfers?
- Which observations can be checked exactly during live transfers, and which require writers to finish?
- Why does repeating a workload seed leave the commit order uncertain?
- What evidence would be needed to distinguish two otherwise identical requests?
