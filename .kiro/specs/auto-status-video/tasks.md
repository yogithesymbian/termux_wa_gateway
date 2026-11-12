# Auto-status video tasks

- [x] Add media classification and route ordinary group videos into the existing exact-group auto-status flow.
- [x] Generalize the pending queue and policy association across images and videos without changing image behavior.
- [x] Add video download/upload/Status construction using `MediaVideo`, preserving applicable metadata and marking success only after send.
- [x] Extend skipped-media persistence compatibly and make `post_previous` publish the newest skipped image or video.
- [x] Cache newly observed configured-group videos and add `yogiwa test-video-group` for the earliest unposted video observed today.
- [x] Add focused tests for video routing, vetoes, mixed-media ambiguity, deduplication, persistence migration, manual retry, and unchanged image behavior.
- [x] Update the gateway baseline and README after runtime implementation.
- [x] Run targeted and full Go tests, Android ARM64 build, and shell syntax checks.
- [ ] Verify on Android with a real incoming group video and confirm Status visibility and playback on a recipient device; record any codec, duration, or size limitation observed.
