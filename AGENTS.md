# MyPOS Agent Guidelines

This document defines the product direction, architecture boundaries, workflow, and quality rules for agents working in the **MyPOS** repository.

## 1. Project identity

- Repository: `efzynx/MyPOS`
- Product: MyPOS, a reusable white-label template for POS, inventory, and accounting applications.
- Purpose: provide a ready core, module structure, documents, and configuration points so a new client project does not start from zero.
- The template is general-purpose. Do not lock the core identity, naming, presets, or workflows to one business field such as food retail, coffee, groceries, or bakery.
- One core may serve many websites or stores. Each website has one active brand configuration, and operational data must be isolated by `website_id`.
- Client-specific details may remain empty, dummy, placeholder, or TBD in the template. They are configuration or onboarding decisions, not blockers for building the reusable core.

## 2. Required reading

Before planning or implementing a feature, read the relevant documents:

- [README.md](README.md): template purpose, locked stack, repository structure, and client onboarding flow.
- [docs/PRD.md](docs/PRD.md): product requirements, roles, scope, modules, business rules, calculations, security, and acceptance criteria.
- [docs/ROADMAP.md](docs/ROADMAP.md): implementation phases, deliverables, dependencies, milestones, and exit criteria.
- [docs/TESTING.md](docs/TESTING.md): testing strategy, test types, module matrix, critical scenarios, CI gates, and release checklist.
- [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md): system boundaries, API contract, tenancy, idempotency, synchronization, deployment, backup, and observability.

If a request conflicts with these documents, surface the conflict and update the affected document in the same change when the maintainer approves the new direction.

## 3. Communication and documentation

- Communicate with the maintainer in **Bahasa Indonesia**.
- Keep responses direct, technical, and concise.
- Do not use emojis or emoticons in chat replies, commit messages, code comments, or technical documentation.
- Repository documentation is written in **English**, unless a document is intentionally maintained in Bahasa Indonesia for product planning. Do not mix languages inside one document without a clear reason.
- Referenced file paths should be clickable Markdown links using the basename when practical.
- Client-facing copy must be formal, professional, and free of placeholder claims presented as finished features.

## 4. Locked stack and architecture

The stack is locked unless the maintainer explicitly changes it:

- Backend: standalone **Go** API with **PostgreSQL**.
- Proposed backend components: `chi` or the Go standard library, `pgx`, `sqlc`, `goose`, and OpenAPI.
- Web frontend: separate **Next.js** application written in **TypeScript**.
- Mobile: Android application written in **Kotlin** with **Jetpack Compose**.
- Architecture: API-first. Web and mobile consume the same backend API.
- The backend owns business rules, authorization, tenancy, transactions, stock changes, HPP/COGS, journals, and reporting consistency.
- Web and mobile must not access PostgreSQL directly and must not duplicate authoritative business calculations.
- Do not move the backend into Next.js route handlers or server actions. Next.js is a client of the Go API.
- Do not introduce Rust, Tauri, Svelte, Capacitor, React Native, or another application stack without explicit maintainer approval.

## 5. Template and client configuration rules

- Keep reusable core behavior separate from client configuration.
- Brand configuration must be centralized and replaceable without editing every page. It includes at least brand name, website name, slug or domain, initials or logo, accent color, tagline, address, phone or WhatsApp, email, receipt header, and receipt footer.
- Default presets must stay neutral, for example MyPOS Emerald, MyPOS Blue, MyPOS Graphite, MyPOS Terracotta, and Brand Netral.
- Dummy data must be clearly marked as dummy and must be removable or replaceable during client onboarding.
- Optional modules must be capable of being enabled or disabled per website or client where the PRD requires it.
- Raw materials, recipes, production, waste, costing method, returns, payment terms, tax, chart of accounts, printer, scanner, cash drawer, offline depth, and domain arrangement are client configuration or TBD items until a client scope defines them.
- Never present a placeholder, dummy flow, or unimplemented module as production-ready.

## 6. Domain and data integrity rules

- Roles are owner, warehouse admin, and cashier unless the PRD is explicitly revised.
- Every operational record that belongs to a website or store must carry and enforce `website_id` isolation.
- Authorization must be enforced in the backend. Hiding a menu in web or mobile is not authorization.
- A completed sale must be recorded once and must consistently update stock, cash or receivable, revenue, HPP/COGS, shift totals, journal entries, dashboards, and reports.
- Financial and inventory mutations must be transactional. Partial writes that leave stock, cash, receivable, or journal state inconsistent are defects.
- Journal entries must balance: total debit equals total credit.
- Money, quantity, tax, discount, and rounding rules must be explicit and tested. Do not use floating-point arithmetic for authoritative money calculations.
- Stock mutations must be auditable. Prefer append-only mutation records and approved adjustments over silent stock overwrites.
- Idempotency keys are required for transaction creation and synchronization operations that can be retried.
- Offline operations must use durable local storage and an outbox or equivalent queue. Retrying synchronization must not duplicate transactions, stock mutations, payments, or journal entries.
- Negative stock, returns, refunds, cancellations, recipe consumption, production output, and waste handling must follow the active client configuration and PRD rules. Do not invent a final policy when the template marks it TBD.

## 7. API rules

- Treat OpenAPI as the contract between backend, web, and mobile.
- Version public API routes, for example `/api/v1`.
- Keep request, response, pagination, filtering, sorting, and error formats consistent.
- Validate all input in the backend, including tenant, role, ownership, state transition, quantity, price, discount, and payment state.
- Never trust client-supplied totals, HPP, stock balances, journal amounts, role, or `website_id` without backend verification.
- API changes must update OpenAPI, backend tests, and affected web or mobile clients in the same change or in an explicitly sequenced set of changes.
- Breaking API changes require a new version or an approved migration path for existing clients.

## 8. Web frontend rules

- Build the web application as a separate Next.js TypeScript client of the Go API.
- Keep brand identity driven by centralized configuration or API-provided website settings.
- Design for responsive phone, tablet, and desktop use. POS and operational screens must remain usable on small Android phone screens and tablets.
- Use clean operational UI: clear hierarchy, disciplined spacing and typography, sentence case, accessible controls, and no decorative AI-dashboard clutter.
- Cover loading, empty, error, offline, permission-denied, and success states for operational screens.
- Do not hard-code client names, domains, receipt text, colors, or business policies into page components.

## 9. Mobile rules

- Build mobile with Kotlin and Jetpack Compose.
- Mobile consumes the same Go API and OpenAPI contract as web.
- Design first for Android tablets while keeping phone layouts usable.
- Local persistence, synchronization, printer, scanner, and cash-drawer behavior must be explicit in the PRD, architecture, and tests before being claimed as supported.
- Hardware integrations must be isolated behind clear interfaces so a client can use different devices without rewriting POS flows.
- Verify critical flows on a real Android device before declaring mobile work complete. A green CI build alone is not device verification.

## 10. Testing rules

Follow [docs/TESTING.md](docs/TESTING.md). At minimum, changes must consider:

- Go unit tests for business rules and calculations.
- Backend integration tests with PostgreSQL for transactions, tenancy, authorization, stock, HPP, journals, and reports.
- Contract tests against OpenAPI.
- Database migration tests, including upgrade and rollback or recovery expectations where applicable.
- Web component and Playwright end-to-end tests for critical POS, inventory, and reporting flows.
- Kotlin unit tests, Compose UI tests, and instrumented Android tests for critical mobile flows.
- Offline and synchronization tests covering retry, duplication, conflict, and recovery.
- Tenant isolation and security tests proving one website cannot read or mutate another website's data.
- Accessibility and responsive tests for phone, tablet, and desktop layouts.
- Hardware tests for printer, scanner, and cash drawer when those integrations are in scope.
- Regression tests for every fixed defect that can reasonably be automated.

The critical end-to-end scenario is purchase or stock receipt, stock mutation, optional recipe or production flow, POS sale, payment or receivable, HPP recording, journal entry, dashboard, and report reconciliation.

## 11. Development workflow

- Work in small, reviewable changes tied to the roadmap phase and module being implemented.
- Do not start a later roadmap phase by silently expanding scope. Record scope changes in the PRD or roadmap.
- Keep backend, web, and mobile changes coordinated through the API contract.
- Use Conventional Commits, for example `feat(backend): ...`, `feat(web): ...`, `feat(mobile): ...`, `fix(pos): ...`, `docs: ...`, `test: ...`, and `chore: ...`.
- Do not commit secrets, credentials, tokens, private keys, production data, or client data.
- Do not commit generated build output, local databases, temporary files, or large binary assets unless the maintainer explicitly approves their location and purpose.
- Preserve unrelated work in the repository. Do not rewrite or delete another contributor's changes to make a task easier.
- Before reporting completion, run the relevant tests and checks, inspect the diff, and state what was verified and what remains unverified.

## 12. Definition of done

A change is done only when:

- The implementation matches the PRD, roadmap phase, architecture, and active client configuration.
- Backend authorization and `website_id` isolation are enforced.
- Business calculations and state transitions are tested.
- OpenAPI and affected clients are updated for API changes.
- Web and mobile states, including error and offline behavior where relevant, are handled.
- Documentation is updated when behavior, scope, configuration, or operations change.
- Relevant automated tests pass.
- Any device, hardware, deployment, or manual verification still outstanding is stated explicitly.
