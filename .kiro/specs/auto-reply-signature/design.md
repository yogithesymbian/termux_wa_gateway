# Design

Define one shared text signature in `cmd/wagwd/autoreply.go` and append it to each current rule response. Change the Native Flow footer in `cmd/wagwd/main.go`. Keep `autoReplyFor` selection and all message IDs unchanged. Update reply tests and document that the AI feature is still planned.

Deploy with a new ZIP and `bash install.sh` on Termux; the existing `~/.wagw` session, token, and state remain intact. A service restart without installing a rebuilt binary does not apply source changes.
