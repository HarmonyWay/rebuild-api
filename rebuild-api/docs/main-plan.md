# Rebuild — MVP Main Plan (Web App + Telegram Bot + LLM API + YooKassa)

## 1. Context & Product Guardrails
Rebuild is an MVP web app for appearance care and style (haircut, skincare, wardrobe, habits). A user answers a short questionnaire and immediately receives a personalized free plan summary, with the full detailed plan, daily habit check-ins, and progress tracking unlocked via a paid subscription.

**Product guardrails (from `mvp.md`):**
- No appearance scores, no face photo scanning, no paywall before the free result.
- Positioning: grooming & style coaching, strictly **not** looksmaxing.
- Timeline: 4–8 weeks, 2 developers (Aleksey: Go backend, architecture, DevOps, payments; Karim: React frontend, product, user interviews).
- Every feature validates demand, retention, or payment. Simplicity over perfect architecture.
- Feature branches + PRs into `main` (no direct pushes). Secrets only in `.env` (never committed).

---

## 2. AI Strategy: LLM API + Own Templates (Not Our Own Model)
For a 2-person team with a 4–8 week MVP, we use a **third-party LLM API**, not a self-hosted or self-trained model:
- One generated plan costs roughly **$0.002–$0.02** via API vs. hundreds of dollars per month for a GPU server plus weeks of ML setup and maintenance.
- Rebuild's unique, tailored user experience comes from **our rule-based templates, safety constraints, and structured prompts in Go** — not from training a base model.
- Once real users generate plans and complete check-ins, we will have our own outcome dataset to evaluate whether fine-tuning is ever worth it.

---

## 3. Confirmed Technical Decisions
| Area | Decision |
|---|---|
| Backend | **Go 1.27** (`rebuild-api/`), `cmd/` + `internal/` layout |
| Database | **PostgreSQL** |
| AI | Third-party LLM API behind a Go `LLMClient` interface + rule-based plan blueprints in Go |
| Default LLM | **Kimi (Moonshot AI)** via OpenAI-compatible `/chat/completions`; model ID & base URL set via `.env` |
| Client platform | Standalone **Web App** (questionnaire, plan, paywall, check-ins) + **Telegram Bot** (reminders, quick check-ins, day-7 follow-up) |
| Frontend | **React + TypeScript + Vite** in `rebuild-web/` (sibling to `rebuild-api/` in the same repo) |
| Web auth | **Telegram Login Widget** (HMAC-SHA256 verified on backend → JWT in `httpOnly` cookie; automatically links `telegram_id` for bot notifications) |
| Payments | **YooKassa subscription** (first payment saves `payment_method_id`; monthly recurring charges via background worker; webhooks for status) |
| Market / Language | Russia / CIS first; Russian-language UI and generated plans (English code & docs) |

---

## 4. Repository Layout & Data Model

### Monorepo Layout (rooted at `rebuild/`)
```
rebuild/
├── rebuild-api/                  # Go 1.27 backend
│   ├── cmd/
│   │   ├── api-server/main.go    # HTTP API, auth, plans, payments, webhooks
│   │   └── bot-worker/main.go    # Telegram bot + daily/day-7/renewal scheduler
│   ├── internal/
│   │   ├── config/               # env parsing & validation
│   │   ├── logger/               # log/slog JSON logger
│   │   ├── db/                   # pgx/v5 pool + golang-migrate runner
│   │   ├── httpserver/           # chi router, CORS, auth middleware, handlers
│   │   ├── auth/                 # Telegram Login HMAC check + JWT issue/verify
│   │   ├── users/                # user repository & service
│   │   ├── questionnaire/        # question schema + answer validation
│   │   ├── plans/                # rule-based blueprint engine + free/paid gating
│   │   ├── llm/                  # LLMClient interface + OpenAI-compatible (Kimi) client
│   │   ├── payments/             # YooKassa client, subscriptions, webhook verification
│   │   ├── checkins/             # daily habit check-ins & streaks
│   │   ├── bot/                  # Telegram bot handlers & inline habit buttons
│   │   └── analytics/            # funnel event logging & conversion query
│   ├── migrations/               # SQL migrations (0001_init, 0002_payments, 0003_checkins)
│   ├── docs/
│   │   ├── mvp.md
│   │   └── main-plan.md          # this document
│   ├── .env.example
│   └── Dockerfile
├── rebuild-web/                  # React + TS + Vite + React Router + TanStack Query + Tailwind
│   ├── src/pages/                # Landing, Onboarding, PlanLoading, Plan, Checkins, PaymentReturn
│   ├── src/components/           # Questionnaire steps, FreeSummary, PaywallCard, HabitList
│   ├── src/api/                  # typed API client
│   └── Dockerfile
├── docker-compose.yml            # local dev: postgres (+ optional api/worker)
├── docker-compose.prod.yml       # VPS: postgres, api-server, bot-worker, caddy (web + /api proxy + HTTPS)
├── .env.example
└── .gitignore                    # extend with node_modules/, dist/, rebuild-web/.env*
```

**Minimal Go dependencies:** `go-chi/chi/v5`, `jackc/pgx/v5`, `golang-migrate/migrate/v4`, `golang-jwt/jwt/v5`, `go-telegram/bot` (or `gopkg.in/telebot.v3`), `robfig/cron/v3`, `google/uuid`, `joho/godotenv`.

### PostgreSQL Data Model
1. **`users`**: `id UUID PK`, `telegram_id BIGINT UNIQUE NOT NULL`, `username`, `first_name`, `photo_url`, `timezone TEXT DEFAULT 'Europe/Moscow'`, `reminder_hour INT DEFAULT 19`, `created_at`, `updated_at`.
2. **`questionnaire_responses`**: `id UUID PK`, `user_id FK`, `answers JSONB` (hair texture/length/density/maintenance, face shape self-report, skin type/concerns/budget, style goal/climate/wardrobe budget, lifestyle/habits, safety flags like pregnancy/sensitivity), `created_at`, `updated_at`.
3. **`plans`**: `id UUID PK`, `user_id FK`, `status TEXT` (`generating` | `ready` | `failed`), `blueprint JSONB` (deterministic rules output), `free_content JSONB`, `full_content JSONB`, `llm_provider`, `llm_model`, `prompt_tokens INT`, `completion_tokens INT`, `error TEXT`, `created_at`, `updated_at`.
4. **`subscriptions`**: `id UUID PK`, `user_id FK`, `status TEXT` (`pending` | `active` | `past_due` | `canceled`), `yookassa_payment_method_id TEXT`, `current_period_start`, `current_period_end`, `created_at`, `updated_at`.
5. **`payments`**: `id UUID PK`, `user_id FK`, `subscription_id FK`, `yookassa_payment_id TEXT UNIQUE`, `amount NUMERIC(10,2)`, `currency TEXT DEFAULT 'RUB'`, `status TEXT` (`pending` | `succeeded` | `canceled`), `is_recurring BOOL`, `created_at`, `updated_at`.
6. **`checkins`**: `id UUID PK`, `user_id FK`, `plan_id FK`, `checkin_date DATE`, `completed_habits JSONB` (e.g. `{"skincare_am": true, "skincare_pm": false}`), `note TEXT`, `created_at`, `UNIQUE(user_id, checkin_date)`.
7. **`analytics_events`**: `id BIGSERIAL PK`, `user_id FK`, `event_name TEXT`, `properties JSONB`, `created_at`.

---

## 5. Core Flows

### 5.1 Auth (Telegram Login Widget)
- Frontend renders Telegram Login Widget (`data-telegram-login="<bot_username>"`, callback or `data-auth-url`).
- `POST /api/v1/auth/telegram` verifies the HMAC-SHA256 hash using `SHA256(TELEGRAM_BOT_TOKEN)` as the secret key and checks `auth_date` freshness (< 24h).
- Upsert user by `telegram_id`, issue JWT in `httpOnly; Secure; SameSite=Lax` cookie.
- `GET /api/v1/me` returns user profile, onboarding state, subscription status, and current plan status.

### 5.2 Questionnaire → Rules Engine → LLM Plan Generation
- **Step A — Go rules (`internal/plans/rules.go`):** Map validated answers into a `PlanBlueprint`:
  - *Haircut:* 2–3 cut directions matching hair texture/density/maintenance tolerance + exact barber instructions + styling do's/don'ts.
  - *Skincare:* safe AM/PM routine (cleanser, moisturizer, SPF + max 1 beginner active). **Hard safety filters in Go:** no strong actives on irritated/sensitive skin; block retinoids/high-% salicylic acid if pregnant/breastfeeding; medical conditions (cystic acne, eczema, rosacea) get a dermatologist referral note, not treatment.
  - *Wardrobe:* 5–7 versatile capsule items + color palette based on style goal, climate, and budget.
  - *Habits:* 3–5 tiny daily actions with stable keys (`skincare_am`, `skincare_pm`, etc.).
- **Step B — LLM (`internal/llm/`):** `POST /api/v1/plans/generate` creates a `plans` row (`generating`) and runs generation asynchronously (frontend polls `GET /api/v1/plans/current`).
  - `LLMClient` interface: `GeneratePlan(ctx context.Context, req PlanRequest) (PlanResponse, error)`.
  - OpenAI-compatible HTTP client configured for Kimi (`LLM_BASE_URL`, `LLM_API_KEY`, `LLM_MODEL`). Model ID is env-driven because Moonshot retires old model families.
  - System prompt enforces: Russian language, supportive grooming coach, **zero appearance ratings**, **zero looksmaxing terminology**, no medical diagnoses, output strictly matching `PlanContent` JSON Schema.
  - Validate JSON server-side; on schema mismatch or 429/5xx, retry once with backoff (45–60s timeout). Save token usage & errors to `plans`.
- **Free vs. Paid split (`GET /api/v1/plans/current`):**
  - *Free (always visible after generation):* personalized profile summary, top 1 priority per area (hair, skin, wardrobe, habits), one action to do today.
  - *Locked (`full_content` stripped server-side unless `subscription.status == 'active'`):* full barber script, complete AM/PM product/ingredient routine, full capsule checklist, 4-week habit plan & daily check-ins.

### 5.3 YooKassa Subscription & Webhooks
- `POST /api/v1/payments/checkout`: create YooKassa payment (`capture: true`, `save_payment_method: true`, amount from `SUBSCRIPTION_PRICE_RUB`, `return_url` → `/payment/return`). Return `confirmation_url`.
- `POST /api/v1/webhooks/yookassa`: on `payment.succeeded` / `payment.canceled`, **always fetch the payment object from YooKassa API** using `YOOKASSA_SHOP_ID` + `YOOKASSA_SECRET_KEY` to verify authenticity before updating `payments` and `subscriptions`. On first success, store `payment_method_id` and set `current_period_end = now() + 30 days`.
- Renewal job in `bot-worker` (hourly): find `active` subscriptions expiring within 24h → charge saved `payment_method_id` (`is_recurring: true`). On failure, mark `past_due` and notify user via Telegram with a re-payment link.

### 5.4 Telegram Bot, Check-ins & Retention
- Bot commands: `/start` (welcome + Web App button), `/today` (today's habits as inline ✅/⏭ buttons → upserts `checkins`), `/plan` (link to web plan), `/status` (streak + subscription expiry).
- Daily scheduler: at each user's `reminder_hour` in their `timezone`, send check-in prompt with inline habit buttons.
- Day-7 follow-up: 7 days after `plans.created_at`, send a Telegram message asking how the routine feels and encouraging them to continue their streak.
- Frontend `/checkins` page shows today's habit checklist, current streak, and a simple 30-day history grid.

### 5.5 Funnel Analytics
Record events at each step: `onboarding_started` → `questionnaire_completed` → `plan_generated` → `free_plan_viewed` → `paywall_viewed` → `checkout_started` → `payment_succeeded` → `checkin_completed` → `day7_followup_sent`.
Provide an internal SQL query / admin-only endpoint `GET /api/v1/analytics/funnel` returning counts and conversion % per stage.

---

## 6. Phased Roadmap (4–8 Weeks)

### Phase 1 — Foundation & Free Plan End-to-End (Weeks 1–2)
*Hypothesis: users complete onboarding and value the free plan.*
- [ ] Update root `.gitignore` (`node_modules/`, `dist/`, `rebuild-web/.env*`); create `.env.example` files; set up GitHub Actions CI (`go vet` + `go test`, `npm run build`).
- [ ] Implement `internal/config`, `internal/logger`, `internal/db`, `internal/httpserver` (chi + CORS + recovery + `/api/v1/health`); wire `cmd/api-server/main.go`.
- [ ] Add `docker-compose.yml` (Postgres) and migration `0001_init.sql` (`users`, `questionnaire_responses`, `plans`, `analytics_events`).
- [ ] Implement Telegram Login Widget verification, JWT cookie auth, user upsert, and `GET /api/v1/me`.
- [ ] Define questionnaire schema + validation; build rule-based `PlanBlueprint` engine with safety filters and unit tests.
- [ ] Build `LLMClient` + Kimi (OpenAI-compatible) client, prompts, JSON schema validation, async generation worker, and `POST /plans/generate` + `GET /plans/current`.
- [ ] Scaffold `rebuild-web` (Vite + React + TS + Tailwind + Router + Query): Landing with Telegram login, 4-step Onboarding, PlanLoading (polling), and free Plan summary view.

### Phase 2 — Paywall & YooKassa Subscriptions (Weeks 3–4)
*Hypothesis: users pay to unlock the detailed plan.*
- [ ] Migration `0002_payments.sql` (`subscriptions`, `payments`).
- [ ] Implement YooKassa client (`internal/payments`), `POST /payments/checkout`, `GET /payments/status`, and verified `POST /webhooks/yookassa`.
- [ ] Enforce server-side free/paid gating on `GET /plans/current`.
- [ ] Frontend: PaywallCard on the plan page, YooKassa redirect flow, `/payment/return` polling page, and unlocked full plan view.
- [ ] Implement funnel event tracking + conversion query; verify test payments in YooKassa test mode.

### Phase 3 — Telegram Bot, Check-ins & Recurring Billing (Weeks 5–6)
*Hypothesis: daily reminders + check-ins drive habit retention and subscription renewals.*
- [ ] Migration `0003_checkins.sql` (`checkins` table + reminder fields on `users`).
- [ ] Implement `POST /api/v1/checkins` (idempotent per day) and `GET /api/v1/checkins` (history + streak calculation).
- [ ] Build `cmd/bot-worker` + `internal/bot`: `/start`, `/today` with inline habit buttons, `/plan`, `/status`.
- [ ] Add cron scheduler: daily user-local reminders, day-7 follow-up, and monthly subscription renewal worker with `past_due` handling.
- [ ] Frontend `/checkins` page (today's checklist, streak counter, 30-day history).

### Phase 4 — Production Deploy & User Validation (Weeks 7–8)
*Goal: live MVP in front of real users.*
- [ ] Create `docker-compose.prod.yml` + Caddy reverse proxy (auto-HTTPS, serves `rebuild-web` static build and proxies `/api` to `api-server`) on the VPS.
- [ ] Configure Telegram webhook/polling and YooKassa production webhook URLs; set up daily Postgres backups and error alerts to an admin Telegram chat.
- [ ] Tune prompts/templates using Karim's user interview feedback; verify funnel metrics and day-7 retention with the first cohort.

---

## 7. Verification & Assumptions

### Verification Strategy
1. **Backend unit & integration tests:** `cd rebuild-api && go test ./... && go vet ./...`
   - Telegram HMAC verification (valid, tampered, expired payloads).
   - Rules engine safety cases (pregnancy → no retinoids; sensitive skin → no harsh acids; medical condition → dermatologist note).
   - LLM client against a mock HTTP server (valid JSON, malformed JSON retry, timeout, 429/500).
   - YooKassa webhook verification and subscription state transitions.
2. **Frontend checks:** `cd rebuild-web && npm run build && npm run lint`.
3. **End-to-end MVP scenario (staging / local + Telegram test bot + YooKassa test shop):**
   - Log in via Telegram on the web → complete questionnaire → plan generates asynchronously → free summary shows value without any appearance score → full plan is locked server-side.
   - Pay with a YooKassa test card → webhook activates subscription → full plan unlocks.
   - Receive `/today` prompt in Telegram → tap habit buttons → streak updates in the web app.
   - Simulate day-7 follow-up and a monthly renewal charge; confirm failed renewal locks paid content gracefully.

### Assumptions
- **Monorepo:** `rebuild-web/` lives alongside `rebuild-api/` in the existing `rebuild/` Git repository.
- **Auth:** Telegram Login Widget is the sole login method for MVP, so no email/password or SMTP setup is needed.
- **Payments:** Aleksey has (or will register) a YooKassa shop with recurring/auto-payments enabled; subscription price is set via `SUBSCRIPTION_PRICE_RUB`.
- **LLM:** `LLM_MODEL` (current Kimi K2/K3 model ID) and `LLM_BASE_URL` are configured via `.env` and verified against the Moonshot console at setup time.

### Out of Scope for MVP
- Face photo upload/analysis, attractiveness scoring, native iOS/Android apps, self-hosted or fine-tuned models, English localization, complex admin dashboard.
