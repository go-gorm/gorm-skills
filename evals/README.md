# Agent evaluations

This directory evaluates whether guidance changes an agent's decisions. It is separate from example regression tests and is not installed with the skill.

Six initial cases cover patch semantics, transactional state changes, modeling invariants, populated-database rollout, diagnosis and error recovery. The first two have broken but compiling Go fixtures and held-out behavioral checks. Four reasoning cases have fixed context and assessor rubrics. Additional ideas are in [scenario-backlog.md](scenario-backlog.md).

## Run an evaluation

Prepare separate directories for baseline and skill-assisted runs:

```sh
python3 evals/run.py prepare patch --out /tmp/gorm-eval-patch-baseline
python3 evals/run.py prepare patch --out /tmp/gorm-eval-patch-assisted --with-skill
```

Give a fresh agent only the prepared workspace and its `prompt.md` / `context.md`. Restrict its working directory and readable task material to that workspace where possible. Do not expose this repository's examples, rubrics, checks, other case answers or the previous implementation conversation. The runner does not itself sandbox or launch an agent.

Keep model/version, tooling, dependencies, time budget and environment comparable. Global skills or prior conversation can contaminate a baseline; record that limitation or use a clean agent environment. Agent evaluation is a separate explicit run; preparing fixtures is not an agent success result.

After the agent finishes a code case, an assessor runs:

```sh
python3 evals/run.py check patch --workspace /tmp/gorm-eval-patch-assisted
```

The script copies the candidate, injects the held-out tests and invokes the `go` on PATH without changing the submission. It needs a working Go toolchain, dependencies and SQLite's CGO prerequisites. It runs candidate Go code: use an isolated authorized environment with no production secrets. It is not a security sandbox. `prepare` never overwrites an existing output directory.

For reasoning cases, review the response against `cases/<id>/rubric.json`. For all cases, inspect the change as well as test output; tests cannot reject every unsafe workaround.

## Scoring and evidence

Each criterion scores 0 (absent/wrong), 1 (partial or unverified), or 2 (correct with task-appropriate evidence). A fatal failure makes the case fail regardless of total score. For code cases, all held-out tests must pass as an additional gate. Do not score keyword presence as understanding.

Record case ID, skill revision/content hash, model/version, baseline/assisted mode, tools, elapsed time, test output, per-criterion scores, fatal failures and evidence paths. Report task pass rate and failure categories separately from time/token cost. Use multiple paired runs before making comparative quality claims; preserve negative outcomes.

## Current status

No baseline-versus-assisted agent comparison has been performed. Deterministic fixture checks are useful for validating this harness, but do not measure an agent's performance. PostgreSQL locking, replica routing and production rollout behavior remain outside the SQLite code checks.
