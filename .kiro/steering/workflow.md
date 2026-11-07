# Spec-driven change workflow

1. Read the baseline spec and relevant code. State the observed behavior, desired behavior, and what must remain unchanged. Do not copy a README claim without checking code.
2. Create `.kiro/specs/<change-name>/requirements.md` for a feature, or `bugfix.md` for a defect. Write testable acceptance criteria and examples, including failure and offline behavior.
3. Write `design.md` with files to change, data and API contracts, sequence, migration/rollback, and risks. Keep new dependencies optional unless justified.
4. Write `tasks.md` with small steps and explicit verification. Then implement the tasks; mark only completed work `[x]`.
5. Compare results with the spec, update affected baseline/README text, and report any unverified Android or recipient-device behavior honestly.
6. Commit before running `scripts/package.sh`; the packager uses `git archive HEAD`. Push only the intended commit and share the ZIP hash when packaging was part of the request.

For this baseline snapshot, the requirements and design describe what exists at commit `f73de4c`; open gaps are listed explicitly and are not authorization to implement them automatically. Future features and fixes get their own spec folders.
