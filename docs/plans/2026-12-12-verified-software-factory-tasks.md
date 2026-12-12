# A0 implementation queue · verified software factory

[Design and acceptance corpus](2026-12-12-verified-software-factory-design.md) · **oro-vsf-a0**

Proposed scope only. Generated from an isolated Oro task graph to avoid dispatching work during design. IDs are local to this snapshot. The epic explicitly depends on every row. Each row has a seven-minute planning estimate for the focused change, excluding build and review. Split underestimated work at the first independently testable seam.

Start with the real CLI failing on the frozen case, then implement in dependency order. Write each named regression first. A selected test count of zero fails. The production files belong beside the tests. Use the stem of each policy test for its source. The CLI definitions live in cmd/oro/cmd_mission.go and cmd/oro/cmd_mission_read.go. The corpus lives under internal/mission/policy/testdata and is shared with the binary test.

## Dependency order

| Task | Purpose | Requires |
|---|---|---|
| oro-vsf-corpus | Freeze the twelve CLI cases | None |
| oro-vsf-types | Define replay value types | corpus |
| oro-vsf-keys | Reject ambiguous case encodings | types |
| oro-vsf-decode | Validate replay domain constraints | keys |
| oro-vsf-author | Select the highest qualified author | types |
| oro-vsf-select | Enforce reviewer independence | author |
| oro-vsf-evaluate | Evaluate required observations | types |
| oro-vsf-compose | Bind review to the chosen author | select, evaluate, decode |
| oro-vsf-read | Bound local fixture input | types |
| oro-vsf-cli | Register offline mission replay | compose, read |
| oro-vsf-binary | Exercise the real binary offline | cli |
| oro-vsf-gate | Require named test pass events | binary |
| oro-vsf-mutants | Demonstrate rejection of four mutants | gate |

## Epic gate

```text
Test: scripts/ci/mission-replay.sh | Cmd: bash scripts/ci/mission-replay.sh | Assert: exit 0 with named PASS events and 12 exact cases. Require recorded mutation proof before closure. Read: docs/plans/2026-12-12-verified-software-factory-design.md Appendix A
```

## Leaf contracts

### oro-vsf-corpus · Freeze the twelve CLI cases

```text
Test: internal/mission/policy/corpus_test.go:TestReplayCorpus | Cmd: go test -count=1 -race -v ./internal/mission/policy -run ^TestReplayCorpus$ | Assert: explicit PASS for TestReplayCorpus. Validate 12 distinct inputs and exact expected bytes, statuses and diagnostics from A.3. Exercise a baseline oro binary to record the missing-command failure separately.
Read: docs/plans/2026-12-12-verified-software-factory-design.md Appendix A, cmd/oro/main_test.go:executeCommand
Signature: func TestReplayCorpus(t *testing.T)
Edges: Missing fixture, altered expectation or duplicate ID fails the corpus test.
```

### oro-vsf-types · Define replay value types

```text
Test: internal/mission/policy/types_test.go:TestReplayWire | Cmd: go test -count=1 -race -v ./internal/mission/policy -run ^TestReplayWire$ | Assert: explicit PASS for TestReplayWire. Round-trip the valid case and emit the exact A.2 report including [] and final LF with the standard JSON encoder.
Read: docs/plans/2026-12-12-verified-software-factory-design.md Appendix A, cmd/oro/main.go:main
Signature: type Case, Profile, Observation, Route, Report per A.3
Edges: Empty route fields stay present. No omitted simulation flag.
```

### oro-vsf-keys · Reject ambiguous case encodings

```text
Test: internal/mission/policy/keys_test.go:TestReplayKeys | Cmd: go test -count=1 -race -v ./internal/mission/policy -run ^TestReplayKeys$ | Assert: explicit PASS for TestReplayKeys. Reject nested duplicate keys, null, unknown or miscased keys, invalid UTF-8 and trailing values. Accept valid keys in any order.
Read: docs/plans/2026-12-12-verified-software-factory-design.md Appendix A, internal/mission/policy/types.go:Case
Signature: func validateKeys(data []byte) error
Edges: Check escaped duplicate spellings, absent fields and wrong JSON types.
```

### oro-vsf-decode · Validate replay domain constraints

```text
Test: internal/mission/policy/decode_test.go:TestReplayDecode | Cmd: go test -count=1 -race -v ./internal/mission/policy -run ^TestReplayDecode$ | Assert: explicit PASS for TestReplayDecode. Call validateKeys then enforce A.1 schema, ID grammar, unique IDs and exact integer ranges. Accept empty profiles and observations.
Read: docs/plans/2026-12-12-verified-software-factory-design.md Appendix A, internal/mission/policy/keys.go:validateKeys
Signature: func Decode(data []byte) (Case,error)
Edges: Reject 65537 bytes, rank 101, version 2, empty required, reserved IDs, duplicate roles or undeclared observations. Accept 65536 padded bytes.
```

### oro-vsf-author · Select the highest qualified author

```text
Test: internal/mission/policy/author_test.go:TestReplayAuthor | Cmd: go test -count=1 -race -v ./internal/mission/policy -run ^TestReplayAuthor$ | Assert: explicit PASS for TestReplayAuthor. Among qualified rank 7 beta and alpha choose alpha. Higher review-only profile cannot win.
Read: docs/plans/2026-12-12-verified-software-factory-design.md Appendix A, internal/mission/policy/types.go:Profile
Signature: func chooseAuthor(profiles []Profile) (Profile,bool)
Edges: Empty returns false. Reverse inputs and verify original slices untouched.
```

### oro-vsf-select · Enforce reviewer independence

```text
Test: internal/mission/policy/select_test.go:TestReplaySelect | Cmd: go test -count=1 -race -v ./internal/mission/policy -run ^TestReplaySelect$ | Assert: explicit PASS for TestReplaySelect. Call chooseAuthor then apply A.2. High selects critic, ordinary selects peer. Test equal ranks in both orders.
Read: docs/plans/2026-12-12-verified-software-factory-design.md Appendix A, internal/mission/policy/author.go:chooseAuthor
Signature: func Select(profiles []Profile, risk string) Route
Edges: No self-review. Report no_implementer or no_reviewer with exact retained fields.
```

### oro-vsf-evaluate · Evaluate required observations

```text
Test: internal/mission/policy/evaluate_test.go:TestReplayEvidence | Cmd: go test -count=1 -race -v ./internal/mission/policy -run ^TestReplayEvidence$ | Assert: explicit PASS for TestReplayEvidence. Evaluate every required check plus review. For missing review and unknown nonempty return [missing:review, unknown:nonempty]. Valid returns non-nil empty slice.
Read: docs/plans/2026-12-12-verified-software-factory-design.md Appendix A, internal/mission/policy/types.go:Observation
Signature: func Evaluate(c Case, r Route) []string
Edges: Stale beats actor mismatch, actor mismatch beats failure. Reject forged runner and author review. Do not mutate slices.
```

### oro-vsf-compose · Bind review to the chosen author

```text
Test: internal/mission/policy/replay_test.go:TestReplayNoBacktracking | Cmd: go test -count=1 -race -v ./internal/mission/policy -run ^TestReplayNoBacktracking$ | Assert: explicit PASS for TestReplayNoBacktracking. Run A.3 named competing-author regression forward, reverse and alternate rank 10. Call Select once, then Evaluate only if routable.
Read: docs/plans/2026-12-12-verified-software-factory-design.md Appendix A, internal/mission/policy/select.go:Select, internal/mission/policy/evaluate.go:Evaluate
Signature: func Replay(c Case) Report
Edges: No backtracking, no evidence errors when unroutable. Verify version and simulation fields.
```

### oro-vsf-read · Bound local fixture input

```text
Test: cmd/oro/cmd_mission_read_test.go:TestMissionReplayFile | Cmd: make stage-assets && go test -count=1 -race -v ./cmd/oro -run ^TestMissionReplayFile$ | Assert: explicit PASS for TestMissionReplayFile. Accept 65536-byte regular file. Bound read to 65537. Reject larger input as invalid_case and missing or nonregular files as case_io.
Read: docs/plans/2026-12-12-verified-software-factory-design.md Appendix A, cmd/oro/main.go:main
Signature: func readReplayCase(path string) ([]byte,error)
Edges: No stdin, URLs or blocking on FIFO. Exercise file replacement before read.
```

### oro-vsf-cli · Register offline mission replay

```text
Test: cmd/oro/cmd_mission_cli_test.go:TestMissionReplayRoot | Cmd: make stage-assets && go test -count=1 -race -v ./cmd/oro -run ^TestMissionReplayRoot$ | Assert: explicit PASS for TestMissionReplayRoot. Wire rootSubcommands to mission replay --file. Call bounded reader, Decode, Replay and OutOrStdout. Compare exact valid JSON with LF through newRootCmd.
Read: docs/plans/2026-12-12-verified-software-factory-design.md Appendix A, cmd/oro/root.go:rootSubcommands, cmd/oro/main_test.go:executeCommand, cmd/oro/cmd_resume.go:newResumeCmd
Signature: func newMissionCmd() *cobra.Command, func newMissionReplayCmd() *cobra.Command
Edges: Propagate output failure, reject positional or missing flag, malformed input has no stdout. Count --file occurrences before any read. Test repeated flags with distinct valid blocked and passing files in both orders, identical paths, mixed --file= and separate arguments, plus an unreadable first path. Require usage error, empty stdout and zero reads via injected reader for every repeated or missing flag. Existing resume help unchanged.
```

### oro-vsf-binary · Exercise the real binary offline

```text
Test: cmd/oro/cmd_mission_binary_test.go:TestMissionReplayBinary | Cmd: make stage-assets && go test -count=1 -race -v ./cmd/oro -run ^TestMissionReplayBinary$ | Assert: explicit PASS for TestMissionReplayBinary. Use staged assets, build ./cmd/oro once into t.TempDir and run all 12 fixtures under isolated home without credentials. Assert exact outputs, diagnostics, exit, task resume help and no created mission state.
Read: docs/plans/2026-12-12-verified-software-factory-design.md Appendix A, cmd/oro/main.go:main, Makefile:stage-assets
Signature: func TestMissionReplayBinary(t *testing.T)
Edges: Unexpected files, omitted cases, timeouts and child errors fail. Use bounded subprocess contexts.
```

### oro-vsf-gate · Require named test pass events

```text
Test: scripts/ci/mission-replay.sh | Cmd: bash scripts/ci/mission-replay.sh | Assert: exit 0. Implement A.3 gate. Require PASS events for every named Go test in this plan, race and count 1, include real binary. Verify failure when any test is skipped or missing.
Read: docs/plans/2026-12-12-verified-software-factory-design.md Appendix A, Makefile:stage-assets, cmd/oro/main_test.go:executeCommand
Signature: bash scripts/ci/mission-replay.sh
Edges: Propagate make, compilation, pipeline and race errors. Only remove gate-owned temporary files.
```

### oro-vsf-mutants · Demonstrate rejection of four mutants

```text
Test: scripts/ci/mission-replay-mutants.sh | Cmd: bash scripts/ci/mission-replay-mutants.sh | Assert: exit 0. Run the clean gate, then the four A.3 mutations separately in disposable copies. Require specific behavioral failures and a final clean pass.
Read: docs/plans/2026-12-12-verified-software-factory-design.md Appendix A, scripts/ci/mission-replay.sh, cmd/oro/root.go:rootSubcommands
Signature: bash scripts/ci/mission-replay-mutants.sh
Edges: Fail if a mutant fails compilation, was not applied or survives. Never modify the working checkout.
```
