# Auto-status network retry tasks

- [x] Add retry-caption configuration, a five-minute per-attempt timeout, and in-memory duplicate suppression.
- [x] Classify publisher failure stages and retry only download/upload failures at 30/60/120-second delays.
- [x] Preserve single-attempt manual commands and normal caption behavior.
- [x] Add an explicit cached-video recovery command that uses the retry caption while auto-status is disabled.
- [x] Make JSON-oriented CLI commands print HTTP error bodies without a secondary `jq` parse error.
- [x] Add focused unit tests.
- [x] Update the baseline, config example, and README.
- [x] Run Go tests, Android ARM64 build, and shell syntax checks.
- [ ] Verify a real 19 MB video across a network change and recipient playback on Android.
