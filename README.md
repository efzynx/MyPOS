# MyPOS

MyPOS is a reusable POS, inventory, and accounting template that can be configured for each client, website, and brand. A new client project should not start from zero: the core, modules, documents, and configuration points are prepared first, then the client's business details are filled in or adjusted.

The repository currently contains planning and guidance documents. Application code has not been added yet.

## Locked stack

- Standalone backend: Go and PostgreSQL.
- Separate web frontend: Next.js and TypeScript.
- Android mobile client: Kotlin and Jetpack Compose.
- API-first architecture. Web and mobile consume the same backend API.
- Multi-website and white-label support: one core for many websites or stores, one active brand per website, and data isolated by `website_id`.
- Application languages: English (`en`) by default and complete Indonesian (`id`) localization.

The proposed backend pieces are `chi` or the Go standard library, `pgx`, `sqlc`, `goose`, and OpenAPI.

## Repository structure

```text
.
├── AGENTS.md
├── README.md
└── docs/
    ├── PRD.md
    ├── TRD.md
    ├── ROADMAP.md
    ├── TESTING.md
    └── ARCHITECTURE.md
```

## Documents

- [AGENTS.md](AGENTS.md): working rules for agents, architecture boundaries, template and client rules, data integrity, API, language, testing, session close, workflow, and definition of done.
- [PRD](docs/PRD.md): product requirements, roles, scope, modules, business rules, calculations, security, acceptance criteria, and product session notes.
- [TRD](docs/TRD.md): technical requirements, stack, API, data, security, application language, synchronization, testing, and technical session notes.
- [Roadmap](docs/ROADMAP.md): build phases, backend, web, and mobile deliverables, dependencies, milestones, and exit criteria.
- [Testing](docs/TESTING.md): testing strategy, test types, module matrix, critical scenarios, CI gates, and release checklist.
- [Architecture](docs/ARCHITECTURE.md): backend, web, and mobile boundaries, API contract, tenant isolation, idempotency, synchronization, deployment, backup, and observability.

Older planning documents that are still in Indonesian will be translated to English gradually. New repository documentation and repository work use English. Personal communication with the maintainer uses Indonesian.

## Using the template for a new client

1. Copy or use this repository as the starting point for the client project.
2. Read the PRD and mark the modules that are active for that client.
3. Fill in the brand, website, domain, contact, language, and receipt configuration.
4. Replace dummy data and placeholders with the client's business rules.
5. Choose the optional modules, such as raw materials, recipes, production, waste, or full offline support.
6. Adjust the roadmap and testing scenarios to the client scope.
7. Implement the backend, web, and mobile clients against the same API contract.

## Placeholder and dummy status

Client-specific details may stay empty, dummy, placeholder, or TBD in the template. Examples include raw-material flow, recipes, production, waste, costing method, return policy, payment methods, printer, scanner, cash drawer, offline needs, domain, tax, and chart of accounts.

These placeholders are not final decisions and do not block preparation of the template core. When the template is used for a specific client, placeholders are filled in, unused modules are disabled, and dummy examples are replaced with client data and rules.

## Session close

Every work session ends by updating the PRD and TRD with dated session notes. The roadmap, testing document, architecture document, and README are also updated when the session affects them.
