# AI reply repair

The prior `ai-reply-role-clarity` fix rejected a bad draft and immediately used a generic local template. The user wants a contextual AI acknowledgement instead.

- For a detailed direct question to Yogi, the first AI draft is checked for role confusion and echoing the sender's alternatives as a new question.
- If the draft fails that check, the gateway makes one bounded corrective AI request for the same inbound message. The correction tells the model why its first draft failed and asks for a short contextual acknowledgement from Yogi's point of view.
- A valid corrected draft is sent with the normal fixed signature. If correction fails or is still invalid, the existing local template is the last fallback.
- At most two model requests occur for one `generateReply` invocation. A correction uses the same request timeout/context and no extra WhatsApp message. Usage shown for a successful corrected reply includes both model requests when both usage objects are available; otherwise do not invent a total.
- Preserve the once-per-day initial DM gate, global daily AI invocation cap, quick-reply behavior, token auth, offline fallback, and no invented joining date or promise.

Acceptance: the reported `join ASAP or one month` example never sends the observed echoed question. A mocked first bad draft followed by a valid contextual draft results in the valid draft; two bad drafts fall back locally.
