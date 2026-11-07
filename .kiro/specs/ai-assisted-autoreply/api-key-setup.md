# OpenAI key setup for the optional AI adapter

The gateway reads the key only after AI is enabled. Keep it private on the Android phone. As of 2026-11-07:

1. Use a separate OpenAI project for the gateway, so usage and spend can be tracked separately. For an unattended service, prefer a project service account; for early personal testing, a user-owned project key is acceptable. Never use an organization Admin key.
2. In **Create new secret key**, name it for this gateway. Choose a finite **Expiration** such as 90 days and set a rotation reminder; avoid `Never` for a key kept on a phone.
3. Choose **Restricted** permissions. Allow **model request / Responses API** access (the dashboard may label the needed scope `Model capabilities: Request` or `Responses: Write`). If the UI has a separate **List models** scope, set it to **Read** only if you want to test model availability through `GET /v1/models`; runtime does not need it. Leave Agents, Traces, Vaults, Voices, Files, Assistants, Batch, and other unused scopes at **None**. Do not choose `Read only`, which cannot make model requests.
4. Under **Allowed models** or project **Model usage**, allow only `gpt-6-luna` for the initial rollout if available to your project. The key's effective access can also be restricted by the project and service-account roles. Check model access with the same key that the gateway will use.
5. Set a project **spend alert** and a small monthly **hard spend limit** appropriate for testing. A hard limit intentionally makes AI calls fail after the cap, so the future gateway must use its local reply fallback. Enforcement can lag slightly.
6. After installing the new ZIP in Termux, run `yogiwa ai-key`. At its prompt, paste the secret key and press Enter; the characters will not appear. It writes `~/.wagw/openai_api_key` with mode `0600`. Set `WAGW_AI_ENABLED="true"` in `~/.wagw/config.env` and run `yogiwa restart`. Never paste the key into chat, source, ZIP, screenshots, or Git. `config.env.example` intentionally contains no secret value.

API billing is separate from ChatGPT billing. Eligible Pro or Business subscribers may have claimable API credits, but verify eligibility and activate them in the API Platform before assuming they cover requests. See [API credits for ChatGPT subscribers](https://developers.openai.com/api/docs/guides/chatgpt-api-credits).

Official references: [API keys and service accounts](https://developers.openai.com/api/docs/guides/api-keys), [permissions](https://developers.openai.com/api/docs/guides/rbac), [model availability](https://developers.openai.com/api/docs/guides/rate-limits), [spend limits](https://developers.openai.com/api/docs/guides/spend-limits), and [GPT-6 Luna](https://developers.openai.com/api/docs/models/gpt-6-luna).
