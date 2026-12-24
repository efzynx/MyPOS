# MyPOS web

Separate Next.js TypeScript client for MyPOS. It consumes the standalone Go API through `NEXT_PUBLIC_API_BASE_URL` and never connects to PostgreSQL directly.

The foundation scaffold includes English and Indonesian dictionaries, neutral brand presets, a login form for dummy template users, website display, active brand loading, and master-data counts from the API.

## Run locally

```bash
cp .env.example .env.local
npm install
npm run dev
```

## Check

```bash
npm run test:i18n
npm run typecheck
npm run build
```

## Session

The access token is kept in memory only. The refresh token stays in an
`httpOnly` cookie set by the API, so JavaScript never reads or stores it.
On reload the client calls the refresh endpoint to restore the session,
then schedules the next refresh shortly before the access token expires.
Refresh is serialized across tabs with the Web Locks API so two tabs do
not rotate the same token. Logging out revokes the session on the server
and clears the cookie.
