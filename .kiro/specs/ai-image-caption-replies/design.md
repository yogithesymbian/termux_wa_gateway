# Design

Add a DM AI text selector in `autoreply.go` that returns plain text or a nonblank image caption plus an `image_caption` source marker. Keep `extractMessageText` and local fallback unchanged. Add `generateCaptionReply` in `ai.go`, sharing the existing bounded Responses request and one-repair behavior while adding a developer instruction that the attached image is unavailable. Reject drafts that claim the image/table has already been checked or assert visual stock facts without evidence; use the local fallback if a corrective request remains invalid. This guard is scoped to image captions only.

No media download, image API input, new secret, or state schema change. Reuse the existing AI daily claim and request timeout. Regression tests cover caption selection, no caption/no group routing, request payload containing caption but no media, safe acknowledgement, and unsafe visual claim. Update README and baseline references. Rollback restores the plain-text selector.
