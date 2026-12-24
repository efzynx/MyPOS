# MyPOS Technical Requirements

MyPOS is a reusable POS, inventory, and accounting template. A new client project should start from this core, then adjust the brand, website, enabled modules, seed data, and business rules. Client-specific details may stay empty, dummy, placeholder, or TBD until that client is defined.

This document records the technical decisions that implementation must follow. Product scope and business behavior live in [PRD.md](PRD.md). System boundaries and deployment details are expanded in [ARCHITECTURE.md](ARCHITECTURE.md).

## Locked stack

The backend is a standalone Go API backed by PostgreSQL. The proposed backend pieces are `chi` or the Go standard library, `pgx`, `sqlc`, `goose`, and OpenAPI.

The web client is a separate Next.js application written in TypeScript. The Android client uses Kotlin and Jetpack Compose. Web and mobile consume the same backend API.

The backend owns business rules, authorization, tenant isolation, transactions, stock changes, cost of goods sold, journals, and report consistency. Web and mobile must not connect to PostgreSQL directly or maintain a second authoritative copy of business calculations.

Do not move the backend into Next.js route handlers or server actions. Do not add Rust, Tauri, Svelte, Capacitor, React Native, or another application stack without explicit maintainer approval.

## Websites, brands, and tenant isolation

One core may serve many websites or stores. Each website has one active brand configuration. Brand name, website name, slug or domain, initials or logo, accent color, tagline, address, phone or WhatsApp, email, receipt header, and receipt footer come from centralized configuration.

Operational data belongs to a website and must be isolated by `website_id`. The backend must enforce that isolation on every read and write. Hiding a menu in a client is not authorization.

Roles are owner, warehouse admin, and cashier unless the PRD changes them. Authorization is checked in the backend for the authenticated user, role, website, record ownership, and state transition.

## API contract

OpenAPI is the contract between the backend, web, and mobile. Public routes are versioned, for example `/api/v1`. Request, response, pagination, filtering, sorting, and error formats stay consistent across modules.

The backend validates tenant, role, ownership, state, quantity, price, discount, payment state, and all other input. Client-supplied totals, cost of goods sold, stock balances, journal amounts, roles, and `website_id` values are never trusted without backend verification.

API errors use stable error codes with an English fallback message. Web and mobile localize the message shown to the user from the error code.

An API change updates OpenAPI, backend tests, and affected clients in the same change or in an explicitly sequenced set of changes. A breaking change needs a new API version or an approved migration path.

## Transactions and data consistency

A completed sale is recorded once. It updates stock, cash or receivable, revenue, cost of goods sold, shift totals, journal entries, dashboards, and reports consistently.

Financial and inventory mutations are transactional. A partial write that leaves stock, cash, receivable, or journal state inconsistent is a defect. Journal entries must balance, with total debit equal to total credit.

Money, quantity, tax, discount, and rounding rules must be explicit and tested. Authoritative money calculations must not use floating-point arithmetic.

Stock changes must be auditable. Use append-only mutation records and approved adjustments instead of silently overwriting stock balances. Transaction creation and synchronization operations that can be retried require idempotency keys.

Negative stock, returns, refunds, cancellations, recipe consumption, production output, and waste follow the active client configuration and PRD rules. Template placeholders marked TBD must not be turned into final policy by guesswork.

## Offline work and synchronization

Offline operations are stored durably on the device and placed in an outbox or equivalent queue. Retrying synchronization must not duplicate transactions, stock mutations, payments, or journal entries.

The exact offline depth is a client decision. The template must keep the synchronization boundary explicit so a client that needs full cashier offline work does not require a redesign of transaction identity, idempotency, conflict handling, or recovery.

## Language support

The application supports English (`en`) and Indonesian (`id`). English is the template default. Indonesian must be complete, not a partial translation.

Users can change the application language, and the choice is stored per user or device. A website or client may set the starting language through brand or website configuration, but the user can still change it.

All user-facing web and mobile text comes from language resources. This includes navigation, buttons, form labels, validation messages, dialogs, notifications, reports, and default receipt text. Brand names, product names, addresses, and other client-entered content are not translated automatically.

Every new language key is added to both `en` and `id` in the same change. One language must not silently fall back to text from the other. Dates, numbers, currency, and time zones follow locale and website configuration.

Repository documentation, branch names, commit messages, pull request text, review comments, file names, code identifiers, and code comments use English. Personal communication with the maintainer uses Indonesian. `AGENTS.md` may remain in Indonesian because it is the maintainer's personal working guide.

## Web and mobile clients

The web client must work well on phones, tablets, and desktops. POS and operational screens remain usable on small Android phones and tablets. Operational screens handle loading, empty, error, offline, permission-denied, and success states.

The Android client is designed first for tablets while keeping phone layouts usable. Local persistence, synchronization, printer, scanner, and cash drawer support must be defined in the PRD, this TRD, architecture, and tests before they are claimed as supported.

Hardware integrations sit behind clear interfaces so a client can use different devices without rewriting POS flows. Critical mobile flows require verification on a real Android device. A green CI build alone is not device verification.

## Code and documentation style

Headings and prose should sound like a person wrote them. Name the subject directly and avoid stiff document-template phrasing. Use bullets only when a list is genuinely easier to read.

Code should be understandable without depending on comments. Use clear names and responsibilities. Comments are sparse and explain only a non-obvious reason, business constraint, external limitation, workaround, or security and consistency decision. Do not comment every line or block, repeat what the code already says, or add file headers, banners, and section dividers that carry no information.

Commit messages use natural English and name the change directly, such as `Update API`, `Add product search`, `Fix stock total`, or `Write session notes`. Do not use template prefixes such as `feat:`, `fix:`, `docs:`, `test:`, or `chore:`, and do not add a scope in parentheses.

## Testing requirements

Follow [TESTING.md](TESTING.md). Testing covers Go unit tests, PostgreSQL integration tests, OpenAPI contract tests, database migrations, web component and Playwright tests, Kotlin unit tests, Compose UI tests, and instrumented Android tests.

Testing also covers English and Indonesian language-key parity, language switching, date, number, and currency formatting, offline synchronization, retry, duplication, conflict, recovery, tenant isolation, security, accessibility, and phone, tablet, and desktop layouts. Printer, scanner, and cash drawer behavior is tested when those integrations are in scope.

The critical end-to-end path is purchase or stock receipt, stock mutation, optional recipe or production flow, POS sale, payment or receivable, cost of goods sold, journal entry, dashboard, and report reconciliation.

## Session close requirements

Every work session ends by updating the PRD and this TRD. This applies when the maintainer says the session is finished, the day's work is done, they are going to sleep, work continues tomorrow, or gives another clear sign that the session is ending.

Use the canonical [PRD.md](PRD.md) and this file. Do not create a new PRD or TRD file for each session. Update the main content when decisions change, then add a dated session note to both documents.

The PRD session note records product decisions, scope, business rules, acceptance criteria, placeholder or TBD changes, completed work, and decisions still waiting on the maintainer or client.

The TRD session note records architecture and stack decisions, API and data changes, security, tenant isolation, language support, synchronization, hardware, deployment, testing, verification results, technical risks, and the next technical step.

Update the roadmap, testing document, architecture document, and README at session close when the session affects them. Session notes must separate completed work, verified work, unverified work, blockers, and proposals. Plans and placeholders must not be written as implemented features.

After the documents are updated, commit and push them when the maintainer has authorized pushing that work. If push approval is still required, request it and make the push status clear before calling the session properly closed.

## Open technical decisions

These items remain client configuration or TBD until a client scope defines them:

- Raw-material flow, recipe consumption, production, and waste handling.
- Inventory costing method and negative-stock policy.
- Return, refund, and cancellation policy.
- Payment methods, receivable terms, and supplier payment terms.
- Tax and rounding rules.
- Printer, scanner, and cash drawer hardware.
- Required offline depth.
- Domain arrangement per website or store.
- Branch and warehouse structure.
- Chart of accounts.

## Session notes

### 2026-12-24

- The reusable client-template direction was confirmed. MyPOS should not start from zero for each client, and unresolved business details may remain dummy, placeholder, or TBD.
- The stack was locked: standalone Go and PostgreSQL backend, separate Next.js TypeScript web client, and Kotlin Jetpack Compose Android client using the same API.
- The template identity was made general, with neutral MyPOS brand presets instead of presets tied to one business field.
- Language rules were defined: personal communication in Indonesian, repository work in English, and complete English and Indonesian application localization with English as the default.
- Writing rules were defined: natural headings and prose, no stiff document-template phrasing, and sparse code comments that explain only non-obvious reasons or constraints.
- The session-close rule was added: every session ends by updating the canonical PRD and TRD, plus any affected roadmap, testing, architecture, or README content.
- Natural commit messages were required. Messages name the change directly, such as `Update API`, without `feat:`, `fix:`, `docs:`, `test:`, `chore:`, or a scope in parentheses.
- Session-close document updates were prepared for the PRD, TRD, README, roadmap, testing, and architecture documents. Older Indonesian planning documents still need gradual English translation.
- Local design notes and reference folders must never be uploaded to the repository. `.gitignore` covers `design/`, `designs/`, `design-notes/`, `design_notes/`, `reference/`, `references/`, and `local-notes/`; these paths must not be force-added, and the file list must be checked before every push.

- Foundation scaffold implemented: Go API with health, brand presets, dummy login, website membership checks, brand, and master-data endpoints for categories, units, suppliers, products, and raw materials; OpenAPI contract in `api/openapi.yaml`; PostgreSQL foundation migration and `sqlc` queries; Next.js web client with complete English and Indonesian dictionaries; Android Compose shell with complete English and Indonesian string resources.
- Tenant isolation is enforced in the backend by website membership. A website outside the user's memberships returns not found, and cashiers cannot manage master data.
- The web design follows the maintainer's local modular mockup design system: neutral brand presets, sidebar with brand block and picker, sticky topbar, grouped navigation with phase labels, panels, cards, tags, meta grid, and a mobile bottom bar. The mockup files remain local in the ignored `design/` folder and were not uploaded.
- Verified: Go tests and vet pass, a local API smoke check returned health, dummy login, product listing, and 404 for another website, web language parity, typecheck, and production build pass, and Android English and Indonesian string keys match.
- Not verified yet: PostgreSQL migration execution, the PostgreSQL repository replacing the in-memory dummy store, real password hashing and refresh-token rotation, Android Gradle build, and Android device behavior.
- Next technical step: wire the PostgreSQL repository with `pgx` and generated `sqlc` code, then replace dummy login with hashed passwords and revocable sessions.

- PostgreSQL wiring and real authentication implemented: the API uses `pgx` with generated `sqlc` queries when `DATABASE_URL` is set, goose migrations run through `cmd/migrate`, and dummy template data is seeded idempotently through `cmd/seed` with a bcrypt password hash from `MYPOS_SEED_PASSWORD`.
- Authentication now uses bcrypt password hashes, short-lived access tokens bound to server-side sessions, opaque refresh tokens stored only as SHA-256 hashes, refresh rotation with reuse detection that revokes the session, logout and per-session revocation, session listing, login rate limiting, and audit entries for login, logout, refresh reuse, and selected master-data creation.
- The in-memory store remains only as a dummy fallback when `DATABASE_URL` is not set. It implements the same repository contract so tenant, role, and session rules stay testable.
- Verified against a local PostgreSQL 16 instance: migrations applied from zero, dummy seed ran twice, API login returned the demo website and product, another website returned 404 for the demo owner, refresh rotated the token, presenting the old refresh token returned 401 and revoked the session, and the gated PostgreSQL integration test passed alongside the unit tests and vet.
- Not verified yet: Android Gradle build and device behavior, web refresh-token storage and automatic refresh, password reset, and production deployment hardening such as TLS termination and secret management.
- Next technical step: complete the remaining Phase 1 management surface for websites, brand, users, and settings, then wire web session persistence and refresh.

- Website, brand, user, and settings management implemented: owners can create a website from the template with its brand, default settings, cash payment method, and owner membership in one transaction; update website and brand with slug and accent-contrast validation; update typed website settings for tax, service charge, rounding, negative stock, low-stock threshold, required shift, transaction number format, and receipt copies; manage payment methods; create users or add existing users, change roles, deactivate accounts, remove memberships, and revoke a user's sessions. The last active owner cannot be demoted, deactivated, or removed, users cannot change their own role or active status, and management changes write audit entries.
- Profile management implemented: users can update name, phone, and locale, and change their password, which revokes every other session.
- The web client now loads brand, settings, payment methods, and website users after login and provides management panels following the mockup design system, with complete English and Indonesian dictionaries.
- Verified: unit tests cover owner-only gates, brand contrast validation, website creation and duplicate-slug conflict, user creation and login, last-owner protection, payment methods, profile update, and password change revoking other sessions. The PostgreSQL integration test also covers settings update, user listing and creation, duplicate-slug conflict, and website creation. Migration `00003_management.sql` applied cleanly to the existing local database and the dummy seed still runs. Web language parity, typecheck, and production build pass.
- Not verified yet: Android Gradle build and device behavior, web refresh-token persistence and automatic refresh, password reset, brand logo upload, and production deployment hardening.
- Next technical step: web session persistence with refresh, then Phase 2 inventory and purchasing.

- Web session persistence and auto-refresh implemented: login and refresh set the refresh token as an `httpOnly`, `SameSite=Lax` cookie scoped to the auth endpoints, the token is omitted from the response body for the web client, cookie refresh requires the custom `X-MyPOS-Client: web` header as a CSRF check, logout clears the cookie, and CORS reflects only configured origins with credentials. Non-web clients keep the body refresh token.
- The web client keeps the access token in memory only, restores the session from the cookie after reload, schedules refresh shortly before access-token expiry, serializes refresh across tabs with the Web Locks API so tabs do not rotate the same token into reuse detection, and logs out by revoking the server session.
- Verified: backend tests cover the web cookie flow, CSRF header rejection, cookie rotation and clearing, CORS preflight, and disallowed origins. A local end-to-end smoke check with a cookie jar confirmed login without exposing the refresh token in the body, refresh after a simulated reload, profile access, logout clearing the cookie, and refresh rejection after logout. Web language parity, typecheck, and production build pass.
- Not verified yet: a real browser session across the Next.js and API origins, Android Gradle build and device behavior, password reset, brand logo upload, and production HTTPS cookie settings.
- Next technical step: Phase 2 inventory and purchasing.

- Phase 2 inventory and purchasing implemented: stock balances with moving-average cost, immutable stock movements with balance before and after, reasoned manual adjustments respecting the negative-stock setting, low-stock flags from website settings, stock batches with expiry on receipt, purchases with items, discount, tax, and shipping, partial or full receiving that moves stock only on receipt, landed-cost allocation of tax, shipping, and discount into average cost, idempotent receiving per idempotency key with over-receive rejection, supplier payable from received value, purchase payments with overpay rejection, balanced journal entries for receiving (inventory against accounts payable) and payment (accounts payable against cash), and a warehouse dashboard summary. Quantities use integer milli-units and money stays in integer minor units. Receiving, payment, and adjustment run in database transactions with row locks in PostgreSQL.
- Inventory and purchasing endpoints are owner and warehouse-admin only. The web client shows the warehouse dashboard, stock list, purchases, and create, receive-remaining, and pay-payable actions following the mockup design system.
- Verified: unit tests cover stock not moving before receipt, partial and full receiving with landed cost, idempotent replay not adding stock twice, over-receive and overpay rejection, payable and inventory value, expiring batches, balanced journals, negative-stock policy, cashier rejection, and tenant isolation. The PostgreSQL integration test covers purchase creation, receiving, replay, summary value and payable, and payment. Migrations applied from zero and the dummy seed runs. Web language parity, typecheck, and production build pass.
- Not verified yet: concurrent receiving under load, unit conversion between purchase and stock units, purchase returns, Android Gradle build and device behavior, password reset, and production hardening.
- Next technical step: Phase 3 POS, payment, receipt, history, and shift.

- Phase 3 POS, payment, receipt, history, and shift implemented: sellable catalog with available stock, one open shift per cashier and website with opening cash, reasoned cash in and cash out, shift closing with expected cash reconciliation and a required note on variance, atomic idempotent checkout with server-side price and COGS snapshots, discount, tax and service charge from website settings in basis points, total rounding, split payments with cash tendered and change, unique non-cash references, stock decrement respecting the negative-stock policy, unique sale numbers per website and day from the configured format, brand receipt snapshots for reprints, sales history, owner-only void with stock and journal reversal, partial or full returns refunding the discounted share with stock restoration, balanced sale, void, and return journals, and an owner sales summary. Checkout requires an open shift when the website setting requires it. Register endpoints are owner and cashier only.
- The web client shows the POS panel following the mockup: shift open and close with reconciliation, catalog, cart, discount, payment method, tendered cash, checkout, receipt preview from the snapshot, and sales history.
- Verified: unit tests cover checkout without a shift, one open shift per cashier, warehouse rejection at the register, discount and change calculation, COGS snapshot, idempotent replay without double stock decrement, payment mismatch and insufficient stock rejection, partial return refund and stock restoration, cash-out and shift reconciliation with variance note enforcement, balanced journals, owner-only void restoring stock, and sales summary excluding voided sales. The PostgreSQL integration test covers shift opening, taxed checkout, replay, and shift closing. Migrations applied from zero. Web language parity, typecheck, and production build pass.
- Not verified yet: concurrent checkout under load, recipe-based stock deduction for processed products, customer receivables, physical receipt printing, Android Gradle build and device behavior, and production hardening.
- Next technical step: Phase 4 recipes, production, waste, and stock opname.

- Phase 4 recipes, production, waste, and stock opname implemented: versioned recipes per product with one active version, ingredient quantities per batch, yield, additional cost, batch cost and unit COGS computed from current ingredient average costs, and margin against selling price. Production runs are atomic and idempotent, validate ingredient availability for the whole run before consuming, record planned and actual yield and waste, allocate waste cost out of finished-goods cost, and post balanced production journals. Standalone waste records decrease stock with a reason and post waste expense. Opname sessions snapshot system quantities as the cutoff, accept physical counts, require submission and owner approval before posting, and apply the snapshot variance to current balances so transactions during counting stay intact, with an inventory adjustment journal. Recipes flagged deduct-on-sale make checkout consume ingredients and snapshot recipe COGS for made-to-order products. Recipe, production, waste, and opname endpoints are owner and warehouse-admin only, with opname approval and posting owner-only.
- The web client shows recipes with COGS and margin, recipe creation, production runs, waste recording, and opname sessions with counting, submit, approve, and post actions following the mockup.
- Verified: unit tests cover recipe COGS and margin against a manual example, production consumption, yield, waste cost, and unit cost, idempotent production replay, over-production rejection without consuming, standalone waste value, opname snapshot, counting, owner-only approval, posting variance, balanced journals, and checkout deducting ingredients with recipe COGS. The PostgreSQL integration test covers raw purchasing, recipe creation, production, replay, and the full opname flow. Migrations applied from zero. Web language parity, typecheck, and production build pass.
- Not verified yet: nested recipes, unit conversion in recipes, expiry-aware ingredient picking, concurrent production under load, Android Gradle build and device behavior, and production hardening.
- Next technical step: Phase 5 accounting and reports.
- The web client now opens on a standalone login screen without the application shell, restores the session from the refresh cookie before showing the form, and after login navigates between per-menu pages (cashier POS, warehouse dashboard, recipes and COGS, master data, users, settings, and brand and website) from the sidebar and mobile bottom bar. Menu entries without an implemented page are not shown. Next.js rewrites `/api/*` to the Go API (`API_PROXY_URL`, default `http://localhost:8080`) so the web client and API can share one origin behind a single public link, which also keeps the httpOnly refresh cookie same-site. Verified with language parity, typecheck, and production build, and by serving the built web client behind a public tunnel with dummy data.

- Phase 5 accounting and reports implemented: a template chart of accounts with trial balance from journal lines, owner-only balanced manual journals against known accounts, operating expenses by category paid from cash, credit sales through a credit payment method that create receivables with customer name and due date, partial receivable payments that add cash without new revenue, payables derived from received purchases, and period close and reopen that block manual journals and expenses dated inside a closed period. Sales report, profit and loss, cash flow, and the owner dashboard are computed from sale snapshots and journals for a date range, so tax collected is not revenue, credit sales become cash only when settled, and reports reconcile with the ledger. The sales report exports as CSV with the same backend numbers. All report and accounting endpoints are owner-only.
- The web client gained an owner reports page with date filters, dashboard metrics, expense recording, receivable payment, payables, and CSV export.
- Verified: unit tests cover credit checkout creating a receivable, partial payment and overpay rejection, payables from purchases, expense and manual journal posting, unbalanced journal rejection, sales report, profit and loss, and cash flow reconciling to manual figures, balanced trial balance, cashier access denial, CSV numbers, and period close blocking then reopening posting. The PostgreSQL integration test covers expenses, manual journals, trial balance, owner dashboard, and period close and reopen. Migrations applied from zero. Web language parity, typecheck, and production build pass.
- Not verified yet: period-close enforcement inside operational modules beyond manual journals and expenses, receivable write-off, bank account separation, consolidated multi-website reports, Android build and device behavior, and production hardening.
- Next technical step: Phase 6 offline and devices.

- Phase 6 offline and devices implemented: device registration per website with owner revocation, and a batch sync endpoint that applies offline sale checkouts exactly once. The client operation id doubles as the checkout idempotency key and each operation outcome is stored, so replaying a batch after a network drop, restart, or reboot returns the original result without a second sale. Expected unit prices captured offline are compared with current prices; price changes, insufficient stock, payment mismatch, inactive products, and missing shifts become conflicts for a human to retry at current values or discard, never silently overwritten. Sync status reports counts, devices, recent operations, and conflicts, and every outcome is audited. Queues are bound to one website and device.
- The web client queues a failed checkout into a local offline outbox with the prices the cashier saw, shows online state and queue length in the topbar, and gained a sync page with sync now, the local queue, server conflicts with retry and discard, and device revocation.
- Android gained the outbox contract: device-generated operation ids, per-website queue ordering, server outcome application, and batch payload building, with English and Indonesian strings. Local database persistence, WorkManager draining, and printer, scanner, and cash drawer hardware still need the target device.
- Verified: unit tests cover device registration, accepted offline checkout, price and stock conflicts, whole-batch replay without a second sale, conflict retry staying conflicted with a stale payment, discard, status counts, and revoked-device rejection. The PostgreSQL integration test covers device registration and accepted sync with replay. Migrations applied from zero. Web language parity, typecheck, and production build pass. Android strings parity passes; the Android build itself is still unverified in this sandbox.
- Not verified yet: Android build and device behavior, local database and background sync on a real device, printer, scanner, and cash drawer hardware, offline returns, production, waste, and opname operations, and production hardening.
- Next technical step: Phase 7 multi-website readiness.

- Phase 7 multi-website readiness implemented: website duplication as a template copies brand, settings, payment methods, categories, and units, plus suppliers, products, and raw materials only when master data copy is explicitly requested; transactions, stock, users, and balances never carry over and the requesting owner owns the new website. Configuration export is a versioned portable document with no operational data or secrets, and import validates it before replacing brand and settings and creating missing payment methods, categories, and units by name. Archiving a website blocks its operations with a clear error while config export and unarchive stay reachable for recovery. Per-website audit logs are readable by the owner, and the consolidated report sums sales and profit across only the websites the requesting user owns.
- The web client gained a clear active-website switcher that reloads every panel for the chosen website and clears cart and sale state, remembers the choice, and skips archived websites. The brand page can create and duplicate websites, export and import configuration as JSON, archive and unarchive, and show the consolidated report.
- Android gained the active website selection contract: archived websites cannot become active, switching requires reloading brand and catalog and clearing cart and shift state, and offline outboxes stay separate per website, with English and Indonesian strings.
- Verified: unit tests cover duplication with master data but zero stock and owner-only users, cross-tenant access returning not found, config export without operational data, import and invalid import rejection, consolidated report excluding other tenants, archive blocking operations while export and unarchive work, and audit log contents. The PostgreSQL integration test covers duplication, archive, unarchive, and consolidation. Web language parity, typecheck, and production build pass. Android strings parity passes; the Android build itself is still unverified in this sandbox.
- Not verified yet: Android build and device behavior, backup and restore per website, usage limits and monitoring, domain provisioning per website, and production hardening.
- Roadmap phases 0 through 7 now have a working core. Remaining work is client-specific business rules, hardware, Android device verification, and production deployment hardening.

- Web redesign variant B ("clean and spacious") implemented after the maintainer protested the messy UI and chose it from three visual mockup variants covering every page. The shell now uses a wide grouped sidebar with an active-website switcher and connection status, one page title, and a secondary logout. POS is a product grid with search and a sticky cart panel showing subtotal, discount, tax, service charge, rounding, total, and change, with out-of-stock products disabled. Warehouse and recipes always render with KPI cards, tables, and empty states instead of silent blank panels. Master data, users, payments, purchases, stock, recipes, productions, sync devices and conflicts, and sales history render as tables with status badges. Money is formatted as Rupiah everywhere and money inputs take Rupiah, tax is edited as a percent, checkboxes sit inline with labels, selects match input height, and buttons have primary, secondary, ghost, and destructive treatments with consistent gaps. Brand settings include a live preview and receipt preview, archive is a separated destructive action, and login has a full-width submit and show/hide password. Verified: web language parity, typecheck, and production build pass; visual re-audit of every page was requested against the running demo.
