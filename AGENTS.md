# Project instructions

Before changing behavior, read `.kiro/steering/product.md`, `tech.md`, `structure.md`, and `workflow.md`, then read `.kiro/specs/gateway-baseline/requirements.md` and `design.md`. These files describe the current implementation, including known gaps; do not treat a gap as a completed feature.

For each new feature or bug fix, create a separate `.kiro/specs/<feature-name>/` with requirements (or `bugfix.md`), design, and tasks before editing runtime code. Record acceptance criteria and which existing behaviors must stay intact. Update the baseline and README when the implementation changes. Follow the user's explicit direction if they ask for a narrower task.

Protect the existing contracts: Termux without root, localhost API with token, offline HTTP availability, persistent session and state, one initial DM auto-reply per sender per Makassar day, exact group allowlist for auto-status, and error-only text fallback for quick replies unless a new spec changes that behavior.

Do not infer message rendering or button usability from WhatsApp server acceptance. Verify on a recipient device when that behavior matters. Keep tokens, session databases, phone numbers, and log contents out of commits.

When producing the ZIP, commit source and documentation first: `scripts/package.sh` archives `HEAD`, then builds the Android binary. Check the archive and working tree before pushing.
