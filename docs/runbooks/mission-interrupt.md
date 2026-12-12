# Check mission recovery across process loss

Run from the Oro source root on macOS or Linux with Python 3.11 or newer, Git and the repository Go toolchain.

```bash
make stage-assets
go build -o ./oro ./cmd/oro
python3 scripts/ci/mission-interrupt.py ./oro -v
```

The parent process creates a temporary repository and private Oro home for every test. Each command runs a fresh copy of the compiled CLI. The test replaces Docker and Claude on the child search path with local transport simulators. They consume synthetic input, record effects and stop at named barriers. Git performs real commits. The fixture never compiles or executes a candidate.

Require all nine named tests to pass. To repeat one case, append its name to the command, for example `Interrupt.test_unrecorded_commit`.

| Test | Expected result |
|---|---|
| `test_before_model_intent` | Kill during source retrieval. Recovery makes the first author call and completes one review. |
| `test_before_create` | Kill at Docker create before any simulated resource exists. Recovery checks for residual containers and completes validation. |
| `test_lost_receipt` | Kill after simulated build output. A retained container blocks a new build. After the fixture retires it, recovery reproduces the uninterrupted candidate evidence. |
| `test_unrecorded_commit` | Kill after Git commits but before the CLI records the candidate. The commit remains on disk, with no adopted candidate and no repeated model call. |
| `test_author`, `test_reviewer` | Kill after a response is emitted but before the transport exits. Resume records an uncertain outcome and rejects further retries. |
| `test_lost_response` | Close the output pipe. Status returns the committed result. Repeating the command cannot duplicate effects. |
| `test_pause`, `test_cancel` | Change the generation during a held build. A concurrent resume fails and the late result cannot start a test or overwrite control state. Only the paused mission can resume. |

These drills exercise the CLI, journal, locks, Git and effect boundaries. They do not measure a real container runtime's retirement behavior or a provider's cancellation guarantees. Run the [live lab](verified-missions.md) separately. The exercises sample specific cut points and do not cover every possible process or filesystem failure.
