# Rebuild — MVP Main Plan (Web App + LLM API + YooKassa)

## 1. Context & Product Guardrails
Rebuild is an MVP web app for appearance care and style (haircut, skincare, wardrobe, habits). A user answers a short questionnaire and immediately receives a personalized free plan summary, with the full detailed plan, habit checklist, and progress tracking unlocked via a paid subscription.

**Product guardrails (from `mvp.md`):**
- No appearance scores, no face scanning or facial-feature flaw analysis, no paywall before the free result.
- Positioning: grooming & style coaching, strictly **not** looksmaxing.
- Timeline: 4–8 weeks, 2 developers (Aleksey: Go backend, architecture, DevOps, payments; Karim: React frontend, product, user interviews).
- Every feature validates demand, retention, or payment. Simplicity over perfect architecture.
- Feature branches + PRs into `main` (no direct pushes). Secrets only in `.env` (never committed).

**MVP focus:** validate the core loop — **questionnaire → free personalized plan → paid subscription** — before building retention automation (Telegram bot / reminders) or photo analysis.

---

## 2. AI Strategy: LLM API + Own Templates (Not Our Own Model)
For a 2-person team with a 4–8 week MVP, we use a **third-party LLM API**, not a self-hosted or self-trained model:
- One generated plan costs roughly **$0.002–$0.02** via API vs. hundreds of dollars per month for a GPU server plus weeks of ML setup and maintenance.
- Rebuild's unique, tailored user experience comes from **our rule-based templates, safety constraints, curated reference catalog, and structured prompts in Go** — not from training a base model.
- Once real users generate plans and complete check-ins, we will have our own outcome dataset to improve prompts and evaluate whether fine-tuning is ever worth it.

---

## 3. Confirmed Technical Decisions
| Area | Decision |
|---|---|
| Backend | **Go 1.27** (`rebuild-api/`), single deployable binary (`cmd/api-server`) with in-process background jobs |
| Database | **PostgreSQL** (relational tables for users/payments/streaks + `JSONB` for flexible plans/answers). No MongoDB |
| AI | Third-party LLM API behind a Go `LLMClient` interface + rule-based plan blueprints in Go |
| Default LLM | **Kimi (Moonshot AI)** via OpenAI-compatible `/chat/completions`; model ID & base URL set via `.env` |
| Client platform | Standalone **Web App** only for MVP. Telegram bot & daily reminders are **cut from MVP** (revisit only if retention data shows a need) |
| Frontend | **React + TypeScript + Vite** in `rebuild-web/` (sibling to `rebuild-api/` in the same repo) |
| Web auth | **Telegram Login Widget** (HMAC-SHA256 verified on backend → JWT in `httpOnly` cookie). Needs only a BotFather token — no running bot server |
| Face & skin input (v1) | **Illustrated self-assessment** in the questionnaire (face shape, hair texture, skin type, main concern). No photo upload |
| Face & skin input (v2, optional) | Photo upload **strictly for skin concerns** (acne, redness, dryness) with explicit consent — never facial feature scoring or attractiveness ratings |
| Image storage | **S3-compatible object storage** (MinIO in Docker locally → Yandex Cloud / Selectel / Cloudflare R2 in prod). Postgres stores URLs & tags only |
| Free vs. paid split | **Teaser of all 4 areas** in free (1 personalized recommendation per area); paid unlocks full step-by-step details for all 4 |
| Payments | **YooKassa subscription** (first payment saves `payment_method_id`; monthly recurring charges via background job; verified webhooks) |
| Market / Language | Russia / CIS first; Russian-language UI and generated plans (English code & docs) |

---

## 4. Repository Layout & Data Model

### Monorepo Layout (rooted at `rebuild/`)
```
rebuild/
├── rebuild-api/                  # Go 1.27 backend
│   ├── cmd/
│   │   └── api-server/main.go    # HTTP API + in-process background jobs (LLM queue, renewals)
│   ├── internal/
│   │   ├── config/               # env parsing & validation
│   │   ├── logger/               # log/slog JSON logger
│   │   ├── db/                   # pgx/v5 pool + golang-migrate runner
│   │   ├── httpserver/           # chi router, CORS, rate limit, auth middleware, handlers
│   │   ├── auth/                 # Telegram Login HMAC check + JWT issue/verify
│   │   ├── users/                # user repository & service
│   │   ├── questionnaire/        # question schema (with face/skin illustrations) + validation
│   │   ├── plans/                # rule-based blueprint engine + free/paid gating
│   │   ├── llm/                  # LLMClient interface + OpenAI-compatible (Kimi) client
│   │   ├── catalog/              # curated reference images (haircuts, looks, products)
│   │   ├── media/                # S3 client, presigned uploads, media metadata
│   │   ├── payments/             # YooKassa client, subscriptions, webhook verification
│   │   ├── checkins/             # web habit check-ins & streaks
│   │   ├── jobs/                 # Postgres-backed worker pool (LLM generation, renewals)
│   │   └── analytics/            # funnel event logging & conversion query
│   ├── migrations/               # SQL migrations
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
├── docker-compose.yml            # local dev: postgres + minio
├── docker-compose.prod.yml       # VPS: postgres, api-server, caddy (web + /api proxy + HTTPS)
├── .env.example
└── .gitignore                    # extend with node_modules/, dist/, rebuild-web/.env*
```

**Minimal Go dependencies:** `go-chi/chi/v5`, `jackc/pgx/v5`, `golang-migrate/migrate/v4`, `golang-jwt/jwt/v5`, `aws-sdk-go-v2` (S3 presign), `robfig/cron/v3`, `golang.org/x/time/rate`, `google/uuid`, `joho/godotenv`.

### PostgreSQL Data Model
1. **`users`**: `id UUID PK`, `telegram_id BIGINT UNIQUE NOT NULL`, `username`, `first_name`, `photo_url`, `created_at`, `updated_at`.
2. **`questionnaire_responses`**: `id UUID PK`, `user_id FK`, `answers JSONB` (face shape self-report, hair texture/length/density/maintenance, skin type/concerns/budget, style goal/climate/wardrobe budget, lifestyle/habits, safety flags like pregnancy/sensitivity), `created_at`, `updated_at`.
3. **`plans`**: `id UUID PK`, `user_id FK`, `status TEXT` (`queued` | `generating` | `ready` | `failed`), `blueprint JSONB`, `free_content JSONB`, `full_content JSONB`, `llm_provider`, `llm_model`, `prompt_tokens INT`, `completion_tokens INT`, `error TEXT`, `created_at`, `updated_at`.
4. **`subscriptions`**: `id UUID PK`, `user_id FK`, `status TEXT` (`pending` | `active` | `past_due` | `canceled`), `yookassa_payment_method_id TEXT`, `current_period_start`, `current_period_end`, `created_at`, `updated_at`.
5. **`payments`**: `id UUID PK`, `user_id FK`, `subscription_id FK`, `yookassa_payment_id TEXT UNIQUE`, `amount NUMERIC(10,2)`, `currency TEXT DEFAULT 'RUB'`, `status TEXT` (`pending` | `succeeded` | `canceled`), `is_recurring BOOL`, `created_at`, `updated_at`.
6. **`checkins`**: `id UUID PK`, `user_id FK`, `plan_id FK`, `checkin_date DATE`, `completed_habits JSONB` (e.g. `{"skincare_am": true, "skincare_pm": false}`), `note TEXT`, `created_at`, `UNIQUE(user_id, checkin_date)`.
7. **`media_assets`**: `id UUID PK`, `owner_user_id UUID NULL` (null = curated catalog image), `kind TEXT` (`haircut_ref` | `look` | `product` | `skin_photo_v2`), `s3_key TEXT UNIQUE`, `public_url TEXT`, `mime_type TEXT`, `width INT`, `height INT`, `tags JSONB` (e.g. `{"face_shape": "round", "hair_texture": "curly"}`), `created_at`.
8. **`analytics_events`**: `id BIGSERIAL PK`, `user_id FK`, `event_name TEXT`, `properties JSONB`, `created_at`.

---

## 5. Core Flows

### 5.1 Auth (Telegram Login Widget — no bot server required)
- Create a bot via `@BotFather` and set the web domain (`/setdomain`) to get a token. We do not run any Telegram update listener.
- Frontend renders Telegram Login Widget (`data-telegram-login="<bot_username>"`).
- `POST /api/v1/auth/telegram` verifies the HMAC-SHA256 hash using `SHA256(TELEGRAM_BOT_TOKEN)` as the secret key and checks `auth_date` freshness (< 24h).
- Upsert user by `telegram_id`, issue JWT in `httpOnly; Secure; SameSite=Lax` cookie.
- `GET /api/v1/me` returns user profile, onboarding state, subscription status, and current plan status.

### 5.2 Questionnaire → Rules Engine → LLM Plan Generation
- **Questionnaire UI:** mobile-friendly multi-step form with **illustrated self-assessment** for face shape, hair texture, and skin type (no photos, no appearance judgments).
- **Step A — Go rules (`internal/plans/rules.go`):** map validated answers into a `PlanBlueprint`:
  - *Haircut:* 2–3 cut directions matching face shape + hair texture/density/maintenance tolerance + exact barber instructions + matched `media_assets` reference photos.
  - *Skincare:* safe AM/PM routine (cleanser, moisturizer, SPF + max 1 beginner active). **Hard safety filters in Go:** no strong actives on irritated/sensitive skin; block retinoids/high-% salicylic acid if pregnant/breastfeeding; medical conditions (cystic acne, eczema, rosacea) get a dermatologist referral note, not treatment.
  - *Wardrobe:* 5–7 versatile capsule items + color palette based on style goal, climate, and budget + curated outfit reference images.
  - *Habits:* 3–5 tiny daily actions with stable keys (`skincare_am`, `skincare_pm`, etc.).
- **Step B — Async LLM (`internal/llm/` + `internal/jobs/`):**
  - `POST /api/v1/plans/generate` inserts a `plans` row with `status = 'queued'` and returns `202 Accepted` immediately.
  - A **bounded worker pool** (e.g. 5 concurrent workers, using `SELECT ... FOR UPDATE SKIP LOCKED`) calls Kimi at a steady rate; frontend polls `GET /api/v1/plans/current`.
  - `LLMClient` interface: `GeneratePlan(ctx context.Context, req PlanRequest) (PlanResponse, error)`.
  - OpenAI-compatible HTTP client configured via `LLM_BASE_URL`, `LLM_API_KEY`, `LLM_MODEL` (model ID is env-driven because Moonshot retires old model families).
  - System prompt enforces: Russian language, supportive grooming coach, **zero appearance ratings**, **zero looksmaxing terminology**, no medical diagnoses, output strictly matching `PlanContent` JSON Schema.
  - Validate JSON server-side; retry once with backoff on schema mismatch or 429/5xx (45–60s timeout). Save token usage & errors to `plans`.
  - **Never let the LLM invent image URLs or product links** — it only selects from real catalog IDs provided in the prompt.
- **Free vs. Paid split (`GET /api/v1/plans/current`):**
  - *Free (teaser of all 4 areas):* personalized profile summary + **1 key recommendation for each area** (haircut, skincare, wardrobe, habits) + one action to do today.
  - *Paid (`full_content` stripped server-side unless `subscription.status == 'active'`):* full barber script with reference photos, complete AM/PM routine with ingredients, full capsule wardrobe checklist, and 4-week habit tracker with daily check-ins.

### 5.3 YooKassa Subscription & Webhooks
- `POST /api/v1/payments/checkout`: create YooKassa payment (`capture: true`, `save_payment_method: true`, amount from `SUBSCRIPTION_PRICE_RUB`, `return_url` → `/payment/return`, `receipt` for Russian fiscalization if required). Return `confirmation_url`.
- `POST /api/v1/webhooks/yookassa`: on `payment.succeeded` / `payment.canceled`, **always fetch the payment object from YooKassa API** using `YOOKASSA_SHOP_ID` + `YOOKASSA_SECRET_KEY` to verify authenticity before updating `payments` and `subscriptions` in one DB transaction. On first success, store `payment_method_id` and set `current_period_end = now() + 30 days`.
- **Renewal job (`internal/jobs`, hourly via cron):** find `active` subscriptions expiring within 24h → charge saved `payment_method_id` using an **idempotency key** (`renewal:{subscription_id}:{period_end}`) so a user is never double-charged. On failure, mark `past_due` and lock paid content until re-payment.

### 5.4 Web Habit Check-ins (No Telegram Bot in MVP)
- Paid users see their 4-week habit checklist on `/plan` and `/checkins`.
- `POST /api/v1/checkins` upserts today's completed habits; `GET /api/v1/checkins` returns the 30-day history and current streak.
- Payment receipts and renewal notices are sent automatically by YooKassa (email). Telegram bot reminders / day-7 follow-ups are deferred until we measure web-only retention.

### 5.5 Funnel Analytics
Record events at each step: `onboarding_started` → `questionnaire_completed` → `plan_queued` → `plan_generated` → `free_plan_viewed` → `paywall_viewed` → `checkout_started` → `payment_succeeded` → `checkin_completed` → `subscription_renewed` / `subscription_past_due`.
Provide an internal SQL query / admin-only endpoint `GET /api/v1/analytics/funnel` returning counts and conversion % per stage.

### 5.6 Image Storage (S3 + Curated Catalog)
- **Files live in S3-compatible object storage; Postgres stores only metadata (`media_assets`).** Never store raw images in Postgres or on the VPS local disk.
- **Local dev:** MinIO container in `docker-compose.yml`. **Prod:** Yandex Cloud Object Storage, Selectel, VK Cloud, or Cloudflare R2 (switch via `S3_ENDPOINT`).
- **Curated catalog (v1):** 50–200 rights-cleared, WebP-optimized reference photos of haircuts and outfits, tagged in `media_assets.tags`. Matched deterministically by the Go rules engine.
- **User uploads (presigned URLs):** frontend calls `POST /api/v1/media/presign` → Go validates auth/type/size and returns a 5-minute S3 `PUT` URL → browser uploads directly to S3 (Go never proxies image bytes).
- **v2 skin photos (optional):** stored in a **private** bucket/prefix, accessible only via short-lived presigned `GET` URLs, with explicit user consent stored.

---

## 6. Load & Scaling Guardrails
1. **LLM queue isolation:** HTTP requests never wait on Kimi. Bounded worker pool caps concurrent LLM calls so traffic spikes queue safely in Postgres instead of causing 429 storms or OOM.
2. **Bounded DB pool:** `pgxpool` `MaxConns = 20`, `MinConns = 2`, `MaxConnIdleTime = 5m`. Index all lookup columns (`users(telegram_id)`, `plans(user_id, created_at DESC)`, `checkins(user_id, checkin_date)`, `payments(yookassa_payment_id)`, `analytics_events(event_name, created_at)`). Avoid N+1 queries.
3. **Offload static & media traffic:** Caddy serves compressed React static files; S3 + CDN serves images; cache questionnaire schema & catalog in memory with short TTL.
4. **External API resilience:** 45–60s timeouts on Kimi/YooKassa, exponential backoff with jitter on 429/5xx, and idempotent webhooks/renewals.
5. **HTTP protection:** per-IP/user rate limiting (`golang.org/x/time/rate`) on `/auth/telegram` and `/plans/generate` to prevent abuse of paid LLM calls; `http.Server` read/write/idle timeouts; graceful shutdown on `SIGTERM`; strict CORS to `WEB_APP_URL`.
6. **Frontend stability:** TanStack Query caching & deduplication, polling backoff (2s → 5s → 10s) on `PlanLoading`, disabled submit buttons during pending requests, `React.lazy` route splitting, WebP images.
7. **Capacity target:** a single **2 vCPU / 4 GB RAM VPS** comfortably handles thousands of users. Scale Postgres to a managed/separate server only when metrics show saturation — no Kubernetes or microservices.

---

## 7. Phased Roadmap

### Phase 1 — Foundation & Free Plan End-to-End (Weeks 1–2)
*Hypothesis: users complete onboarding and value the free plan.*
- [ ] Update root `.gitignore` (`node_modules/`, `dist/`, `rebuild-web/.env*`); create `.env.example` files; set up GitHub Actions CI (`go vet` + `go test`, `npm run build`).
- [ ] Implement `internal/config`, `internal/logger`, `internal/db`, `internal/httpserver` (chi + CORS + rate limit + recovery + `/api/v1/health`); wire `cmd/api-server/main.go`.
- [ ] Add `docker-compose.yml` (Postgres + MinIO) and initial migration (`users`, `questionnaire_responses`, `plans`, `media_assets`, `analytics_events`).
- [ ] Implement Telegram Login Widget verification, JWT cookie auth, user upsert, and `GET /api/v1/me`.
- [ ] Define illustrated self-assessment questionnaire + validation; build rule-based `PlanBlueprint` engine with safety filters and unit tests.
- [ ] Seed curated S3 catalog (50–200 haircut/outfit images) + `internal/catalog` matching.
- [ ] Build `LLMClient` + Kimi client, prompts, JSON schema validation, bounded `jobs` worker pool, and `POST /plans/generate` + `GET /plans/current`.
- [ ] Scaffold `rebuild-web`: Landing with Telegram login, multi-step illustrated Onboarding, PlanLoading (polling), and free Plan teaser view (1 tip per area).

### Phase 2 — Paywall & YooKassa Subscriptions (Weeks 3–4)
*Hypothesis: users pay to unlock the detailed plan.*
- [ ] Migration for `subscriptions` and `payments`.
- [ ] Implement YooKassa client (`internal/payments`), `POST /payments/checkout`, `GET /payments/status`, and verified `POST /webhooks/yookassa`.
- [ ] Enforce server-side free/paid gating on `GET /plans/current`.
- [ ] Frontend: PaywallCard on the plan page, YooKassa redirect flow, `/payment/return` polling page, and unlocked full plan view.
- [ ] Implement funnel event tracking + conversion query; verify test payments in YooKassa test mode.

### Phase 3 — Habit Check-ins, Renewals & Production Launch (Weeks 5–6)
*Hypothesis: structured habit tracking keeps paying users engaged through renewal.*
- [ ] Migration for `checkins`; implement `POST /api/v1/checkins` and `GET /api/v1/checkins` (streak + 30-day history).
- [ ] Frontend `/checkins` page (today's checklist, streak counter, history grid).
- [ ] Implement hourly subscription renewal job with idempotency keys and `past_due` handling; test renewals and cancellations in YooKassa test mode.
- [ ] Create `docker-compose.prod.yml` + Caddy (auto-HTTPS, serves `rebuild-web` and proxies `/api`) on the VPS; configure S3 bucket + CDN, YooKassa production webhook, daily Postgres backups, and error alerts.
- [ ] Run a k6/hey load test with a mocked LLM client (200 concurrent onboarding users), then launch to the first cohort and review funnel conversion with Karim's user interviews.

### Post-MVP (Build Only If Data Justifies It)
- **Telegram Bot & Reminders:** add only if web-only check-in retention or month-2 renewal is low.
- **Optional v2 Skin Photo Analysis:** photo upload strictly for skin concerns (acne/redness/dryness) with explicit consent and private S3 storage — never facial feature scoring.

---

## 8. Verification & Assumptions

### Verification Strategy
1. **Backend unit & integration tests:** `cd rebuild-api && go test ./... && go vet ./...`
   - Telegram HMAC verification (valid, tampered, expired payloads).
   - Rules engine safety cases (pregnancy → no retinoids; sensitive skin → no harsh acids; medical condition → dermatologist note; catalog image IDs match user tags).
   - LLM client against a mock HTTP server (valid JSON, malformed JSON retry, timeout, 429/500) and bounded worker pool concurrency.
   - YooKassa webhook verification, subscription state transitions, and renewal idempotency (no double charges).
   - S3 presign endpoint (auth required, file size/type limits).
2. **Frontend checks:** `cd rebuild-web && npm run build && npm run lint`.
3. **End-to-end MVP scenario (staging / local + Telegram test login + YooKassa test shop):**
   - Log in via Telegram on the web → complete illustrated questionnaire → plan queues and generates asynchronously → free summary shows 1 useful tip for each of the 4 areas without any appearance score → full plan is locked server-side.
   - Pay with a YooKassa test card → webhook activates subscription → full plan with reference images unlocks → complete a daily habit check-in and see the streak update.
   - Simulate a monthly renewal charge and a failed renewal (`past_due`), confirming paid content locks gracefully.

### Assumptions
- **Monorepo:** `rebuild-web/` lives alongside `rebuild-api/` in the existing `rebuild/` Git repository.
- **Auth:** Telegram Login Widget is the sole login method for MVP (requires a BotFather token and verified domain, but no bot backend). No email/password or SMTP setup needed.
- **Payments:** Aleksey has (or will register) a YooKassa shop with recurring/auto-payments enabled; subscription price is set via `SUBSCRIPTION_PRICE_RUB`.
- **LLM:** `LLM_MODEL` (current Kimi K2/K3 model ID) and `LLM_BASE_URL` are configured via `.env` and verified against the Moonshot console at setup time.
- **Images:** MVP uses curated, rights-cleared reference images stored in S3; users do not upload photos in v1.

### Out of Scope for MVP
- Telegram bot, daily reminder cron, day-7 bot follow-up.
- Face scanning, facial feature analysis/scoring, user photo uploads (optional v2 skin-only analysis excluded from v1).
- Native iOS/Android apps, self-hosted or fine-tuned models, MongoDB, English localization, complex admin dashboard.
