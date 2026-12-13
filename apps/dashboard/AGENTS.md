# Dashboard Web App - Agent Instructions

> **IMPORTANT**: Please read the root [AGENTS.md](file:///Users/sohamdhande/Docs_Local/nst-events/AGENTS.md) first.

## Stack Notes
- **Framework**: Next.js App Router
- **Data Fetching**: React Query
- **Authentication**: In-memory access token, HttpOnly refresh-token cookie. Extend `lib/api.ts` and `lib/auth-store.ts` if they exist — never create a second auth system.

## Read before any screen work
- [docs/frontend/web/IMPLEMENTATION_CONTRACT.md](file:///Users/sohamdhande/Docs_Local/nst-events-docs/docs/frontend/web/IMPLEMENTATION_CONTRACT.md)
- [docs/frontend/web/SCREEN_INDEX.md](file:///Users/sohamdhande/Docs_Local/nst-events-docs/docs/frontend/web/SCREEN_INDEX.md)
- The individual screen spec in `docs/frontend/web/<screen>.md` for whatever is being worked on.
- [docs/frontend/shared/API_DEPENDENCY_MATRIX.md](file:///Users/sohamdhande/Docs_Local/nst-events-docs/docs/frontend/shared/API_DEPENDENCY_MATRIX.md) — verify every API call against this before writing it.

## Commands
Run these commands from the `apps/dashboard` directory:
- **Install**: `npm install`
- **Dev**: `npm run dev`
- **Build**: `npm run build`
- **Typecheck**: `npm run typecheck`
- **Lint**: `npm run lint`
- **Test**: `npx vitest` (from devDependencies)

## Build Order
1. App shell
2. Auth/session
3. API client
4. React Query provider
5. Error boundary
6. Loading primitives
7. Screens (in the order listed in `SCREEN_INDEX.md`)

<!-- BEGIN:nextjs-agent-rules -->

## This is NOT the Next.js you know

This version has breaking changes — APIs, conventions, and file structure may all differ from your training data. Read the relevant guide in `node_modules/next/dist/docs/` (resolved from this file's directory; in monorepos the `next` package may not be visible from the repo root) before writing any code. Heed deprecation notices.

This block is written and re-added by `next dev` — verify at `node_modules/next/dist/server/lib/generate-agent-files.js`. Removing it from a diff only re-creates the uncommitted change; committing it with your work keeps the tree clean.

<!-- END:nextjs-agent-rules -->
