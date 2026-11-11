# Bugfix: AI reply confuses who must answer

Later behavior: `.kiro/specs/ai-reply-repair/` adds one corrective AI attempt before the local fallback described here.

Observed example: sender asks `Hallo Mas Yogi, mau tanya perihal ini jdinya mas bisa join asap or one month?`; generated reply asks whether *the account owner* can join ASAP or one month later. This echoes the decision back to the sender and sounds like the assistant does not understand who is being asked.

Requirements:
- The reply must speak as an automatic acknowledgement from Yogi's account. A sender's direct question about Yogi's availability, joining date, or decision must not be answered with an invented commitment or echoed as a new question to the sender.
- For a detailed direct question, generated output that asks the sender to restate/choose the same alternatives must be rejected; use the existing local fallback. A valid short acknowledgement may be used.
- Brief or underspecified messages may still ask for details. Existing one-initial-DM-per-sender-per-Makassar-day gate, AI budget, signature/receipt, quick reply behavior, offline fallback, and token boundary remain intact.
- Preview must use the same guard as production. Never write the sender's chat content into logs or specs beyond this redacted example.

Acceptance: the example never produces the observed `Maksudnya ... bisa join ASAP atau satu bulan lagi, ya?` reply. API failures and rejected drafts use local fallback without invented usage receipt.
