# AI conversational replies and button follow-up

Status: implementation in progress. Affects baseline R5 and extends `ai-assisted-autoreply`.

- With `WAGW_AI_ENABLED=true`, an eligible plain-text DM with useful details may receive one short AI-written Indonesian reply. The model must not promise action, availability, or a response time on the owner's behalf. The gateway appends its fixed signature and an actual usage receipt when available.
- Every production DM auto-reply, including the local `ping` response and button follow-up, SHALL carry the fixed signature. The initial interactive message uses the same wording in its footer.
- Ambiguous openings continue to receive the existing two-button quick reply. A transport error still triggers the existing plain-text fallback. Server acceptance never proves recipient rendering.
- An inbound button click is valid only when it quotes a quick-reply message ID previously sent by this gateway to the same private chat. Ignore group, broadcast, self, malformed, unrecognized, untracked, and duplicate clicks.
- At most one button follow-up per sender per Asia/Makassar day, independent of the initial daily reply. The selected button informs the AI prompt. `Penting / Mendesak` must include a phone-call option for genuine urgency. Ask for detail only when absent.
- If AI is disabled, unavailable, over budget, times out, or produces invalid output, use the existing local template appropriate to the event. Never attach invented token usage.
- A local authenticated preview command must show the selected initial reply for supplied sample text without sending WhatsApp or changing the initial daily reply marker. AI preview calls count against the global daily AI cap.
- Preserve localhost token auth, offline health, one initial reply per sender/day, group Status scope, session persistence, and Termux no-root installation.

Live acceptance: use a separate recipient phone to confirm quick-reply rendering, button taps, AI reply wording, footer, and fallback. Local tests cannot prove WhatsApp delivery.
