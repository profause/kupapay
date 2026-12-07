# Transfer Module — Implementation Plan (Ghana → Côte d'Ivoire, chatbot-first, manual settlement)

- **Status:** Draft for review
- **Date:** 2026-12-06
- **Scope:** `internal/transfer` module, ops API, bot channel, manual collection verification and manual XOF payout
- **Grounding:** current repo (`internal/{auth,fees,payment,quote,rate,user}`, `pkg/{routing,validation,eventbus,config,redact}`, goose migrations, fx modules)

---

## 1. Executive Summary

Kupapay needs a **transfer aggregate** that models the full remittance lifecycle — quote/pricing lock, GH collection instructions, sender proof submission, ops verification of funds received, manual XOF payout in CI, and completion — with a bot as the only customer channel.

The bot must **never** own money state. It collects intent and data, calls transfer-module operations, and renders server-generated instructions. Ops acts through an authenticated internal API. No payment-provider APIs: collection verification and payout are **recorded manual actions** behind interfaces (`CollectionVerifier`, `PayoutProvider`) so provider APIs can replace the manual implementations later without touching the domain.

Recommended delivery: **ops API + transfer core first**, deterministic bot flow second, **AI conversational layer last** behind a feature flag with a scripted fallback. Rough effort: **~4–6 weeks with 2 engineers** for MVP through manual payout; **+2–3 weeks** for the AI layer and hardening.

---

## 2. Objectives

1. One transfer record that is the single source of truth for pricing, recipient, collection, payout, and audit history.
2. A pregenerated, unique, short reference the sender can type into MTN MoMo / bank transfer.
3. A state machine that makes double-payout, stale-state, and replay impossible by construction.
4. Ops can verify GH receipts and record CI payouts with a complete audit trail.
5. Bot user completes the flow without contacting staff; ops can take over a conversation when needed.
6. Every customer-facing message is traceable to a persisted event (durable outbox, not best-effort goroutines).
7. No provider API required to launch; provider integration is a future swap, not a rewrite.

---

## 3. Scope

### In scope
- `internal/transfer` module: domain model, FSM, store, service, ops HTTP API, bot-facing operations, swagger.
- Corridor config for GH (GHS) → CI (XOF) with allowed origin methods (BANK, MTN) and destination providers (ECOBANK, MTN, WAVE, ORANGE).
- Reference generation and uniqueness.
- Pricing snapshot (rate + fee) with a transfer-specific validity window.
- Proof-of-payment upload (screenshot/reference/amount) with file validation and checksum.
- Ops verification: confirm/reject receipt, reason codes, audit.
- Manual payout recording: start/complete/fail, payout attempts, external ref + receipt.
- Durable notification outbox + dispatcher (bot messages).
- Bot webhook adapter (Telegram first), conversation session persistence, deterministic flow; AI tool-calling layer.
- RBAC for ops (`ops` role), webhook shared-secret auth.
- Metrics/logging/redaction, runbook, staging dry run.

### Out of scope (deliberately)
- Any payment-provider API integration (NIBSS/Paystack/Wave/MTN/Ecobank APIs) — interfaces only.
- Automated bank/MoMo statement ingestion and auto-matching.
- Card payments, merchant/payout APIs for third parties, multi-currency beyond the corridor.
- Double-entry ledger, accounting exports (recommended as phase 6, not launch-blocking).
- KYC document verification/AML screening vendors — manual review gate only.
- WhatsApp/Instagram channels (adapter interface designed to allow them).

---

## 4. Assumptions

1. Single deployable API service; bot webhook runs in the same binary (bot calls the transfer **service in-process**, so no service-to-service auth is needed at launch).
2. Ops users authenticate with the existing JWT (`/api/v1/auth/token`) and carry the `ops` role in `auth_clients.roles`.
3. Bot users are identified by channel chat ID + verified phone (OTP); they are not `auth_clients`.
4. Rate/fee are locked at transfer creation for a configurable window; after expiry the sender must re-quote (business decision below).
5. Rounding: GHS to 2 dp (half-up), XOF to 0 dp. Fees are charged in GHS on the send side.
6. Screenshot is **supporting evidence only**; confirmation requires a matching reference + amount in the GH operating account statement.
7. XOF payout happens from a Kupapay CI operating balance per provider; ops performs it in the provider app and records the provider transaction ID.
8. One active payout attempt per transfer; a retry requires the previous attempt marked failed.
9. Evidence files are stored on local disk at launch (volume), behind an `EvidenceStore` interface.
10. The LLM never receives full account numbers or ops notes; sensitive fields are collected through deterministic form steps.

---

## 5. Open Questions (decide before Phase 1 completes)

| # | Question | Recommended default | Impact if wrong |
|---|---|---|---|
| Q1 | Rate lock window and behaviour on expiry? | Lock at creation; `AWAITING_PAYMENT` valid 30 min; after expiry re-quote and require sender confirmation | Pricing disputes, FX loss |
| Q2 | Fee allocation — is the fee converted to XOF or retained in GHS? | Fee retained in GHS; receive amount = `amount × midRate` (not `(amount+fee) × rate`) | Incorrect payout |
| Q3 | Refund policy when payout fails after receipt? | `PAYOUT_FAILED → REFUND_PENDING → REFUNDED`, ops-executed, same reference | Customer money stranded |
| Q4 | KYC/AML thresholds and who reviews? | Manual review step inserted after `PAYMENT_CONFIRMED` above a configurable GHS threshold | Regulatory exposure |
| Q5 | Bot platform(s)? | Telegram only for launch; channel-agnostic interface | Rework of adapter |
| Q6 | LLM provider and PII posture? | Model sees masked data only; tool results minimized; self-host option evaluated | Data-protection breach, cost |
| Q7 | Ops interface: API only or admin UI? | API + minimal internal UI in phase 2 | Ops can't work at volume |
| Q8 | Evidence retention period and access? | 7 years (fintech norm), ops-only, access audited | Compliance gap |
| Q9 | Who owns CI provider credentials and daily reconciliation? | Named ops owner per provider, daily statement check | Undetected payout failures |
| Q10 | Does a `users` row represent the sender, or is bot identity sufficient? | Link to `internal/user` by verified mobile | KYC/audit gaps |
| Q11 | Unmatched inbound payment (money received, no transfer) handling? | Ops "orphan receipt" queue with manual linking | Locked funds |

---

## 6. Architecture Impact

### 6.1 New module layout (follows existing conventions)

```
internal/transfer/
  model.go        // Transfer, enums, FSM table, recipient/origin/pricing snapshots, DTOs
  repository.go   // interface used by service (fakes in tests)
  store.go        // bun implementation, conditional status updates
  service.go      // CreateTransfer, SubmitProof, transitions, ops actions
  reference.go    // reference generator (format + uniqueness)
  payout.go       // PayoutProvider interface + ManualProvider
  evidence.go     // EvidenceStore interface + local-disk impl
  handler.go      // bot-facing + ops HTTP handlers (swagger)
  route.go        // Mount: ops surface + bot/webhook surface
  module.go       // fx wiring
  scheduler.go    // expiry ticker (no separate worker binary exists today)
internal/notification/
  outbox.go       // outbox model + poller + dispatcher
  templates.go    // message rendering (never LLM-generated for money facts)
internal/bot/
  channel.go      // Channel interface (Inbound/Outbound)
  telegram.go     // webhook + send
  session.go      // bot_sessions store
  flow.go         // deterministic state machine steps
  agent.go        // optional LLM tool-calling layer (flagged)
```

### 6.2 Transfer state machine

```
                     ┌────────────────┐
 create ───────────► │AWAITING_PAYMENT│ ── expire ──► EXPIRED
                     └───────┬────────┘ ── cancel ──► CANCELLED
                             │ submit proof
                             ▼
                     ┌─────────────────┐  reject  ┌──────────────────┐
                     │PAYMENT_SUBMITTED│ ───────► │PAYMENT_REJECTED  │
                     └────────┬────────┘ ◄──────── └──────────────────┘
                              │ confirm (ops)        resubmit
                              ▼
                     ┌─────────────────┐
                     │PAYMENT_CONFIRMED│ ──► COMPLIANCE_REVIEW (optional, flag)
                     └────────┬────────┘
                              │ payout start (ops)
                              ▼
                     ┌──────────────────┐  fail   ┌───────────────┐
                     │PAYOUT_IN_PROGRESS│ ──────► │PAYOUT_FAILED  │
                     └─────────┬────────┘ ◄────────└───────────────┘
                               │ complete (ops)       retry
                               ▼                      ▼
                         ┌──────────┐          REFUND_PENDING ──► REFUNDED
                         │   PAID   │
                         └──────────┘
```

Enforcement rules:
- Every transition is a single `UPDATE transfers SET status=$to WHERE id=$id AND status=$from`; affected rows ≠ 1 → `409 Conflict`.
- Ops-only transitions require the `ops` role; bot-user transitions require ownership (`transfer.sender_chat_id`).
- Each transition writes `transfer_status_history` + one outbox row in the **same DB transaction**.
- Terminal states are immutable except via explicit new records (refund payout).

### 6.3 Data model (new migration: `task migrate:create -- create_transfer_tables`)

| Table | Key columns | Notes |
|---|---|---|
| `transfers` | `id`, `reference` (unique, short), `status`, `corridor`, `send_currency`, `send_amount`, `fee_amount`, `total_payable`, `receive_currency`, `receive_amount`, `rate_mid`, `rate_source`, `pricing_snapshot jsonb`, `sender_chat_id`, `sender_phone`, `recipient_name`, `recipient_country`, `recipient_method_type`, `recipient_provider_code`, `recipient_account_number`, `recipient_phone`, `origin_method_id`, `origin_instructions jsonb`, `payment_window_expires_at`, `pricing_expires_at`, `created_at`, `updated_at`, `completed_at` | CHECK on status; index `(status, created_at)`, unique `reference`, unique `(sender_chat_id, idempotency_key)` |
| `transfer_status_history` | `id`, `transfer_id`, `from_status`, `to_status`, `actor_type` (SYSTEM/OPS/BOT_USER), `actor_id`, `reason`, `metadata jsonb`, `created_at` | Append-only audit |
| `transfer_payment_proofs` | `id`, `transfer_id`, `kind` (SCREENSHOT/REFERENCE), `file_path`, `mime`, `size_bytes`, `sha256`, `claimed_amount`, `claimed_reference`, `sender_note`, `created_at` | Screenshot + typed reference |
| `transfer_verifications` | `id`, `transfer_id`, `source` (BANK_STATEMENT/MOMO_SMS/EMAIL), `matched_reference`, `received_amount`, `statement_at`, `verified_by`, `created_at` | What ops actually matched |
| `transfer_payouts` | `id`, `transfer_id`, `attempt_no`, `provider_code`, `amount`, `status` (STARTED/PAID/FAILED), `external_ref`, `receipt_path`, `executed_by`, `reason`, `started_at`, `completed_at` | Unique `(transfer_id, attempt_no)`; only one STARTED per transfer |
| `notification_outbox` | `id`, `transfer_id`, `event`, `payload jsonb`, `attempts`, `next_attempt_at`, `sent_at`, `last_error` | Polled dispatcher, at-least-once |
| `idempotency_keys` | `key`, `scope`, `request_hash`, `response_ref`, `created_at` | Bot redelivery + ops retries |
| `bot_sessions` | `chat_id`, `channel`, `phone_verified`, `state`, `draft jsonb`, `updated_at` | Phase 4 |
| `transfer_corridors` | `source_country`, `source_currency`, `destination_country`, `destination_currency`, `min_amount`, `max_amount`, `allowed_origin_types`, `allowed_destination_providers`, `quote_ttl_seconds`, `payment_window_seconds`, `active` | Seed GH→CI by migration |

Do not rely on `bun` `NewCreateTable` for these: use the goose migration for CHECK constraints, FKs, partial unique indexes (one `STARTED` payout), and seeds.

### 6.4 API surface

Existing surfaces: `Public`, `JWT`, `Webhooks` in [surfaces.go](../../pkg/routing/surfaces.go); only Public and JWT are wired in [routes.go](../../cmd/api/routes.go).

Add:
- **Ops surface** `/internal/v1` — JWT + `RequireRoles("ops")`:
  - `GET /transfers?status=&stuckFor=` (list, cursor pagination)
  - `GET /transfers/{id}` (detail incl. proofs, history, payout attempts)
  - `POST /transfers/{id}/payment/confirm` `{source, matchedReference, receivedAmount, statementAt}`
  - `POST /transfers/{id}/payment/reject` `{reasonCode, note}`
  - `POST /transfers/{id}/payout/start` `{providerCode}` — returns payout instruction sheet
  - `POST /transfers/{id}/payout/complete` `{externalRef, receipt?}`
  - `POST /transfers/{id}/payout/fail` `{reasonCode}`
  - `POST /transfers/{id}/refund` (phase 3)
  - `GET /transfers/{id}/proofs/{proofId}` (streamed, audited)
- **Webhook surface** `/webhooks/v1` — shared-secret header + `update_id` dedupe: `POST /telegram`.
- **No public transfer API at launch.** Bot operations are in-process service calls; a later mobile app would mount on the JWT surface.

### 6.5 Auth/RBAC prerequisite (real gap today)

[authctx.Principal](../../internal/authctx/authctx.go) carries only `ClientID`, so `RequireRoles` cannot work: it reads `PrincipalFrom` ([middleware.go](../../internal/auth/middleware.go)) which keys `c.Locals(principalKey{})` — a key nothing ever sets; both middleware paths write through `authctx.With`. Fix before ops endpoints:
1. Add `Roles []string` (and `Username`) to `authctx.Principal`.
2. Populate roles from JWT claims and from the API-key `Client.Roles` in `RequireAuth`.
3. Rewrite `RequireRoles` to read `authctx.From(c)`.
4. Add `RequireServiceSecret` for the bot webhook (constant-time compare).

### 6.6 Pricing / rate lock

Current quote lifetime is 3 minutes ([service.go](../../internal/quote/service.go)) and `GetByID` rejects expired quotes. Manual confirmation makes that unusable. Recommended: the **transfer owns its pricing snapshot** (`receive_amount`, `rate_mid`, fee, `pricing_expires_at`), computed via `rate.Service.Exchange` + `fees.Service.GetByDirection`, and the transfer window is configurable (default 30 min). Do not reuse a `quote` row as the source of truth for a multi-hour manual process; keep `quote` for the interactive "how much will they get" display if needed.

### 6.7 Bot + AI architecture

- Inbound Telegram webhook → `bot.Channel` → `bot.flow` (deterministic steps) → `transfer.Service` calls.
- All money facts (amounts, reference, account numbers, statuses) are rendered from persisted records by templates, never generated by the LLM.
- Sensitive fields (account number, phone, recipient name) are collected via deterministic keypad/form steps; the LLM handles intent, FAQ, status lookups, and orchestration.
- `create_transfer` is two-phase: `prepare_transfer` returns a server-signed `confirm_token` bound to a draft hash + expiry; `confirm_transfer` is the only mutation. Prompt injection cannot change recipient/amount after token issuance.
- Tool schema (allow-list): `get_rates_estimate`, `prepare_transfer`, `confirm_transfer`, `get_transfer_status`, `resubmit_reference`, `cancel_unpaid_transfer`, `handoff_to_ops`. No refund/amount-edit tools.
- AI layer is flagged off by default until the deterministic flow and ops path are proven; fallback is the scripted flow.

### 6.8 Notifications

[eventbus](../../pkg/eventbus/eventbus.go) is in-process and documented as non-durable. Payment-confirmed and payout messages must not be lost, so writes go to `notification_outbox` in the same transaction as the status change; a dispatcher polls and sends via the bot channel with backoff, `attempts`, and dead-letter after N. Eventbus may still fan out in-process for non-critical observers.

### 6.9 Config additions (`pkg/config/config.go`)

- `TransferConfig`: corridor defaults, min/max GHS, quote TTL, payment window, max proof size, allowed MIME types, evidence dir, stale-transfer thresholds.
- `BotConfig`: Telegram token, webhook secret, AI enabled flag, LLM provider key/model.
- `NotificationConfig`: poll interval, max attempts, backoff.

---

## 7. Implementation Plan

### Phase 0 — Decisions and plumbing (2–3 days)
T0.1 business-rule ADR · T0.2 RBAC fix · T0.3 surfaces wiring · T0.4 config.

### Phase 1 — Transfer core (5–7 days)
Domain + FSM, migration/store, reference generator, `CreateTransfer` with pricing snapshot + idempotency, read models, transition service.

### Phase 2 — Collection + ops verification (4–6 days)
Submit payment details, evidence upload, ops confirm/reject with audit, expiry scheduler, verification record.

### Phase 3 — Manual payout (3–4 days)
Recipient validation, payout provider interface + manual impl, start/complete/fail, receipt evidence, failure/refund path.

### Phase 4 — Bot + AI (7–10 days)
Channel adapter, session store, deterministic flow, outbox dispatcher, AI tool layer, handoff.

### Phase 5 — Hardening and launch (4–6 days)
Limits, observability, swagger, security review, staging E2E with real money, runbook/SOP.

Suggested first sprint: **T0.1–T0.4, T1.1–T1.4** (core create path returning payment instructions, no bot yet).

---

## 8. Task Breakdown

Sizes: **S** < 4h · **M** 4–8h · **L** 1–3 days · **XL** > 3 days.

### Phase 0

| ID | Objective | Files / modules | Deps | Size | Acceptance criteria |
|---|---|---|---|---|---|
| T0.1 | ADR: rate lock, fee conversion, rounding, refunds, KYC thresholds, retention | `docs/adr/000x-transfer-rules.md` | — | S | All Q1–Q4, Q8 answered and signed off |
| T0.2 | Roles flow through middleware | `internal/authctx/authctx.go`, `internal/auth/middleware.go`, `internal/auth/service.go` | — | S | JWT and API-key requests expose roles via `authctx.From`; `RequireRoles("ops")` returns 403 for non-ops, 200 for ops; tests cover both auth types |
| T0.3 | Add ops + webhook surfaces; mount order verified | `pkg/routing/surfaces.go`, `cmd/api/routes.go`, `internal/auth/middleware.go` | T0.2 | S | `/internal/v1/*` requires JWT+ops; `/webhooks/v1/*` requires secret header; existing routes unchanged; routing tests extend |
| T0.4 | Transfer/bot/notification config with validation | `pkg/config/config.go`, `.env.example` | — | S | Invalid TTL/min/max fails startup with a clear message; defaults documented |

### Phase 1

| ID | Objective | Files / modules | Deps | Size | Acceptance criteria |
|---|---|---|---|---|---|
| T1.1 | Domain model, enums, FSM table, DTOs, repository interface | `internal/transfer/model.go`, `repository.go` | T0.1 | M | Table-driven test enumerates every allowed/forbidden transition incl. terminal states |
| T1.2 | Migration + bun store with conditional updates | `migrations/*_create_transfer_tables.sql`, `internal/transfer/store.go` | T1.1 | M | Unique reference enforced; `WHERE status=$from` update returns conflict on stale write; one `STARTED` payout enforced by partial index |
| T1.3 | Reference generator using payment method `ReferenceFormat` | `internal/transfer/reference.go` | T1.2 | S | Collision retried; format short/alphanumeric for MoMo; tests cover conflict path |
| T1.4 | `CreateTransfer`: corridor/limit/recipient validation, origin method resolution, rate+fee snapshot, expiries, history, outbox, idempotency | `internal/transfer/service.go` | T1.2, T1.3, existing `rate`/`fees` | M | Corridor GH→CI only; inactive method rejected; same idempotency key returns same transfer; snapshot immutable; amounts match rate service in tests |
| T1.5 | Owner read model: `GetForSender`, status polling | `internal/transfer/service.go` | T1.4 | S | Cross-sender access returns not-found; expired payment window reflected |
| T1.6 | Central `Transition` with audit + outbox in one tx | `internal/transfer/service.go` | T1.2 | M | Illegal transition 409; history and outbox written atomically; actor recorded |

### Phase 2

| ID | Objective | Files / modules | Deps | Size | Acceptance criteria |
|---|---|---|---|---|---|
| T2.1 | `SubmitPaymentDetails` (reference, claimed amount, paid-at) → `PAYMENT_SUBMITTED`; resubmission from `PAYMENT_REJECTED` | `internal/transfer/service.go` | T1.6 | M | Reference must equal transfer reference; wrong state 409; resubmit allowed only from rejected |
| T2.2 | Evidence upload (multipart) + local `EvidenceStore` | `internal/transfer/evidence.go`, `handler.go`, `route.go`, reuse `BindAndValidateForm` | T2.1 | M | Rejects > configured size and non-image MIME; stores sha256; path not exposed publicly; ops-only download audited |
| T2.3 | Ops list/detail/confirm/reject with role guard | `internal/transfer/handler.go`, `route.go` | T0.2, T2.1 | M | Confirm writes verification + history + outbox; reject requires reason code; non-ops 403; stale status 409 |
| T2.4 | Expiry scheduler (fx lifecycle ticker) | `internal/transfer/scheduler.go` | T1.6 | S | Awaiting transfers past window → `EXPIRED`; proof submitted never expires; interval configurable |
| T2.5 | Expiry warning notification (T-10 min) | `internal/notification/*` | T4.3 | S | One warning per transfer; outbox row unique per (transfer, event) |

### Phase 3

| ID | Objective | Files / modules | Deps | Size | Acceptance criteria |
|---|---|---|---|---|---|
| T3.1 | Recipient validation/normalization for CI providers | `internal/transfer/model.go` (+ `pkg/validation` tag if needed) | T1.1 | S | BANK requires account number; MoMo requires CI MSISDN; unsupported provider rejected with field errors |
| T3.2 | Payout instruction + start/complete/fail endpoints | `internal/transfer/handler.go`, `service.go` | T2.3 | M | Start requires `PAYMENT_CONFIRMED`; second start 409; complete requires external ref; receipt optional/required per ADR |
| T3.3 | `PayoutProvider` interface + `ManualProvider` | `internal/transfer/payout.go` | T3.2 | S | Domain has no provider API calls; swapping implementation requires no service change; covered by fake in tests |
| T3.4 | Failure/retry/refund path | `internal/transfer/service.go`, `model.go` | T3.2, T0.1 | M | `PAYOUT_FAILED` allows retry or `REFUND_PENDING`; refund recorded with evidence; no path from `PAID` to any other state |

### Phase 4

| ID | Objective | Files / modules | Deps | Size | Acceptance criteria |
|---|---|---|---|---|---|
| T4.1 | `bot.Channel` interface + Telegram webhook/send | `internal/bot/channel.go`, `telegram.go`, `handler.go`, `route.go` | T0.3 | M | Secret header enforced; duplicate `update_id` ignored; send retries with backoff; token read from env only |
| T4.2 | Session store + deterministic scripted flow | `internal/bot/session.go`, `flow.go` | T4.1, T1.4 | M | Happy path GH→CI in staging payload tests: amount → recipient → method → confirm → instructions → proof → status |
| T4.3 | Durable outbox dispatcher + templates | `internal/notification/outbox.go`, `templates.go`, fx module | T1.4 | M | At-least-once, idempotent per (transfer,event); dead-letter after max attempts; payment-confirmed message includes reference and amount from DB |
| T4.4 | AI agent with tool allow-list + confirm token | `internal/bot/agent.go` | T4.2, T0.1 | L — new external dependency, prompt/eval tooling, security review | Prompt-injection tests cannot alter recipient/amount after token issue; no PII beyond masked values in model context; AI-off fallback passes T4.2 tests |
| T4.5 | Ops handoff | `internal/bot/flow.go`, ops endpoints | T4.2, T2.3 | S | Escalation creates an ops-visible queue item; ops can send one free-form message to the chat; transfer state unchanged |

### Phase 5

| ID | Objective | Files / modules | Deps | Size | Acceptance criteria |
|---|---|---|---|---|---|
| T5.1 | Velocity/rate limiting per chat and per phone | `internal/transfer/service.go`, `pkg/ratelimit` | T4.2 | S | N transfers/day and M/minute enforced with clear bot message; 429 equivalent path tested |
| T5.2 | Metrics, alerts, redacted logs | `internal/transfer/*`, `pkg/logger`, `pkg/redact` | T2.3, T3.2 | S | Dashboard shows transfers by status and age; alert when `PAYMENT_SUBMITTED` > 2h or `PAYOUT_IN_PROGRESS` > 24h; no account numbers/PII in logs (test) |
| T5.3 | Swagger annotations + regenerate docs | `internal/transfer/handler.go`, `docs/` | all endpoints | S | `task swagger` clean; `TestSwaggerDocIsServed` still green; all ops endpoints documented |
| T5.4 | Staging dry run with real money | ops runbook | T3.4, T4.3 | M | End-to-end GHS→XOF: reference matched, confirmed, paid, receipt stored, customer notified at each step |
| T5.5 | Security review | — | T4.4 | S | Upload, webhook auth, RBAC, idempotency, PII/LLM flow signed off |
| T5.6 | Ops SOP + support playbook | `docs/ops/transfer-sop.md` | T5.4 | S | SOP covers confirm/reject criteria, payout steps per provider, failure/refund, daily reconciliation |

---

## 9. Dependencies

**Internal**
- [payment methods model](../../internal/payment/methods/model.go) — origin account details, `ReferenceFormat`, `SupportedCurrency`, fee/pool accounts.
- [payment providers model](../../internal/payment/providers/model.go) — provider codes/status.
- `rate.Service.Exchange`, `fees.Service.GetByDirection` — pricing.
- `pkg/validation` (`BindAndValidateForm`, `phone`), `pkg/redact`, `pkg/logger`, `pkg/ratelimit`, `pkg/eventbus`.
- `pkg/routing` surfaces + [auth middleware](../../internal/auth/middleware.go) (requires T0.2/T0.3).
- Goose migrations; no worker binary exists — scheduler must be an fx lifecycle ticker in the API process (or `cmd/worker` added).

**External**
- Telegram Bot API (webhook + send) — external but non-payment.
- LLM provider (phase 4) — data-processing agreement required.
- Object storage (optional; local disk at launch).
- No payment-provider APIs (by design).

---

## 10. Risks

| Risk | Impact | Likelihood | Mitigation |
|---|---|---|---|
| Fake/edited payment screenshot | Payout without funds | High | Screenshot never sufficient; require reference + amount match in statement/SMS; `transfer_verifications` record by named ops |
| Rate exposure during manual window | FX loss | Medium | Explicit lock TTL; re-quote after expiry; corridor margin config; daily FX report |
| Double payout on retry/race | Direct financial loss | Medium | Conditional `UPDATE ... WHERE status`; one `STARTED` payout partial index; idempotency keys on ops endpoints |
| Duplicate bot submissions (webhook redelivery) | Duplicate transfers | High | `update_id` dedupe + `idempotency_keys` on create |
| Lost notifications (in-process bus) | Customer confusion, support load | High | Transactional outbox + dispatcher + dead-letter |
| PII sent to LLM | Privacy/regulatory breach | Medium | Sensitive fields collected via forms; masked tool context; no raw recipient data in prompts; provider DPA |
| Prompt injection changes payee | Fraud | Medium | Two-phase create with server-signed confirm token bound to draft hash; no amount/recipient tools |
| Ops error (wrong recipient/provider) | Loss, reputational | Medium | Instruction sheet rendered from stored record; double-entry confirmation step; payout receipt required |
| Unmatched inbound payment | Customer funds held | Medium | Orphan receipt queue; ops SOP; daily reconciliation report |
| Regulatory licensing/KYC gap | Legal exposure | Medium | ADR + legal review before launch; manual review gate and thresholds |
| Provider app outages | Payout delay | Medium | Payout SLA messaging; manual retry; status transparency |
| Stale `payment_methods` config | Sender pays to wrong account | Low | Snapshot instructions into transfer; validate method ACTIVE at creation; config change audit |

---

## 11. Acceptance Criteria

1. Creating a GH→CI transfer returns a unique reference, amount to pay (amount+fee), origin account instructions, receive amount, and both expiries; repeating with the same idempotency key returns the identical transfer and creates no second row.
2. Any illegal state transition (including a second payout start, or any write on `PAID`) returns `409` and leaves `transfer_status_history` unchanged.
3. A sender can submit a screenshot/reference; the proof row stores size, MIME, and SHA-256; files above the limit or with disallowed MIME types are rejected with `400`.
4. Ops can confirm a payment only with a matching reference and records source, amount, and statement timestamp; the action writes history + outbox atomically and is attributed to the ops user.
5. Ops-only endpoints return `403` for non-ops tokens and `401` without credentials; the bot webhook returns `401` without the shared secret.
6. Every customer-facing status message originates from a persisted outbox row; killing the process after commit but before send results in delivery after restart (no loss).
7. With AI enabled, a crafted message attempting to change recipient or amount after the confirmation step fails and is logged; with AI disabled, the scripted flow covers the full journey.
8. Staging dry run pays one real transfer from GH collection to CI payout with receipts stored and notifications delivered at each step.
9. `go build ./...`, `go vet`, targeted tests, and `task swagger` are clean; docs test still passes.
10. No account numbers, phone numbers, or names appear in application logs (asserted by a redaction test).

---

## 12. Definition of Done

- All Phase 1–3 acceptance criteria met; bot flow (scripted, plus AI behind a flag) completes the journey.
- State machine and store race conditions covered by tests, including concurrent transition attempts.
- Migration applied in staging and production; rollback script verified.
- Ops SOP, refund policy, and reconciliation runbook published and walked through with ops.
- Security review signed off (uploads, webhook auth, RBAC, idempotency, PII/LLM).
- Metrics/alerts live; dashboards reviewed for one week in staging.
- Swagger regenerated; API overview in `main.go` updated if auth description changes.
- Evidence retention and access policy documented and enforced.

---

## 13. Recommendations

1. **Build ops before the bot.** A working ops API and a recorded manual payout are the product; the bot is a thin client. This de-risks the AI work and gives an immediate fallback channel (staff can operate even if the bot is down).
2. **Enforce the FSM in SQL, not only in Go.** Conditional updates + partial indexes make double payout structurally impossible, even with future consumers.
3. **Treat screenshots as evidence, never as proof.** Confirmation must match reference + amount against the bank/MoMo statement; store who verified and from which source.
4. **Two-phase transfer creation with a server-signed confirm token.** This is the single most important defense against prompt injection and bot bugs — the LLM can prepare but cannot commit a mutated payee.
5. **Outbox from day one.** The repo's own eventbus doc says it is non-durable; missing a "payment confirmed" message creates support load and erodes trust.
6. **Provider interfaces now, APIs later.** `PayoutProvider`/`CollectionVerifier` with manual implementations means the eventual Wave/MTN/Ecobank integration is a new file, not a refactor of the transfer state machine.
7. **Extend `authctx.Principal` with roles before any ops endpoint** — today `RequireRoles` is effectively dead code, and shipping an admin surface on it would be an authentication hole.
8. **Make the corridor data, not code.** A `transfer_corridors` row (limits, TTLs, allowed providers) lets ops adjust GHS→CI without a deploy and makes the second corridor additive.
9. **Keep quote display and transfer pricing distinct.** Do not stretch the 3-minute quote into the transfer window; snapshot pricing on the transfer and re-quote on expiry.
10. **Plan the ledger.** Once volume grows, add a double-entry ledger tied to transfer events (collected, fee retained, payout disbursed) — it is the only reliable basis for reconciliation and audits.
