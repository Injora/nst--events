# Tekron 3.0 fest hub

`/tekron` is a separate area for the inter-college fest. Students from any college sign in with an emailed link. Campus sign-in and its email domain rule are unchanged.

| Page | Who | What |
| --- | --- | --- |
| `/tekron` | Everyone | Explore events. Signed-in students also see their own events, venues, teams and submissions |
| `/tekron/login` | Students | Request a single-use sign-in link (15 minutes) |
| `/tekron/onboarding` | Students | Complete the profile, pre-filled from the Unstop import |
| `/tekron/profile` | Students | View and edit the profile |
| `/tekron/admin` | Platform, faculty and club admins | Import an Unstop CSV and see welcome emails |

## Run locally

Set up `.env` as usual, with `NODE_ENV=development`, `ALLOW_INSECURE_COOKIES_LOCAL_DEV=true` and `ADMIN_DATABASE_URL` pointing at a local PostGIS database. From the repository root:

```bash
pnpm install
set -a; . ./.env; set +a

DATABASE_URL="$ADMIN_DATABASE_URL" pnpm --filter @nst/database db:migrate:deploy
pnpm --filter @nst/database build
node scripts/seed-tekron.js

# Terminal 1: API on :3001
(cd services/backend && TEKRON_DEV_ADMIN_ID=7e4a0000-0000-4000-8000-000000000001 go run ./cmd/api)

# Terminal 2: web app on :3000
NEXT_PUBLIC_API_URL=http://localhost:3001 pnpm --filter @nst/dashboard exec next dev -p 3000
```

## Try the whole flow

1. Open `http://localhost:3000/tekron/admin` and choose **Use local dev admin**.
2. Pick Chrono Hack and import `docs/tekron/sample-unstop-registrations.csv`. Expect 7 rows: 5 added, 1 duplicate, 1 invalid, 5 emails.
3. Read the emails in the API console, or on the admin page.
4. Open `/tekron/login`, enter `aarav.menon@example.com`, and open the link printed in the API console.
5. Complete the profile. The hub then shows Chrono Hack with its venue and team.

To see real emails, run Mailpit (`docker run --rm -p 1025:1025 -p 8025:8025 axllent/mailpit`) and open `http://localhost:8025`.

## Good to know

- Edit email copy in `services/backend/internal/modules/tekron/templates/`. Restart the API afterwards, because the files are embedded.
- The CSV needs an email column. Name, phone, college, team and registration ID are optional, and common Unstop header spellings are recognised.
- A student gets one welcome email in total, however many events they are imported into. Importing again retries only emails that failed.
- Events are managed in the `tekron_events` table. There is no editor yet.
- SMTP has no TLS or login yet. Add both to `mailer.go` before using a hosted provider.
