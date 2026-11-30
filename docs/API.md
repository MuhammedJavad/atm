# API

Base path: `/api/v1`. Every request uses the v1 auth stub’s fixed local identity. Headers and bodies cannot override it.

## Goals

POST/GET `/goals`; GET/PUT/DELETE `/goals/{id}`.

Create/update fields: `title`, `type` (`year` or `month`), `in` (`YYYY-MM-DD`), nullable `parentId`, and nullable `description`. Year dates normalize to January 1 and month dates to the first of the month. Monthly parent links must reference yearly goals in the same year.

List filters: `type`, `year`, `month`, `parentId`, and repeated `id` values. Detail/list records contain `id`, `title`, `description`, `type`, `in`, `parentId`, `createdAt`, and `updatedAt`.

## Tasks

POST/GET `/tasks`; GET/PUT/DELETE `/tasks/{id}`.

Create/update fields: `title`, nullable `description`, nullable `notes`, nullable `goalId`, required `on` (`YYYY-MM-DD`), optional `weekStart`, and nullable `start`/`end`. Goal links may reference either yearly or monthly goals. Times must be supplied together, with end after start; `HH:mm` and `HH:mm:ss` are accepted and normalized to seconds. Omitted `weekStart` is calculated as the Monday of `on`; an explicit value must match that Monday. PUT also accepts `completed` (defaults to false).

List filters: `goalId`, `goalTree` (the goal and its direct child goals), `completed`, `on`, and `weekStart`. Detail/list records include the editable fields, `id`, `completed`, `createdAt`, and `updatedAt`. The backend allows overlapping task times.

Descriptions store raw Markdown in PostgreSQL `TEXT`, with a maximum of 65,535 UTF-8 bytes (not characters). Whitespace and Markdown formatting are preserved. Descriptions must be valid UTF-8 CommonMark; unmatched formatting is treated as literal text. Raw HTML, control characters other than tabs/newlines, and unsafe link/image destinations are rejected with HTTP 422. Allowed URL schemes are HTTP, HTTPS, and mailto, plus relative links; protocol-relative URLs are rejected. Code examples may contain literal HTML. Renderers must keep raw HTML disabled and apply safe URL handling. Omitted or null descriptions are stored as null; empty strings are accepted. PUT omission/null clears the description. Task notes remain a separate field with their existing 1,000-character limit. Existing records receive null descriptions.

## Responses and updates

Responses follow the actual HTTP envelope:

```json
{"is_success":true,"message":"Operation succeeded","data":{},"errors":[]}
```

List data is an array (including `[]` for no matches). GET detail data is one resource. Create/update data contains `entityId`. IDs are positive uint64 JSON **numbers**, so browser clients must preserve their decimal tokens without converting them to JavaScript doubles. Audit timestamps use UTC; planning dates remain date-only strings.

Create/read/update/task-delete return HTTP 200. Goal-delete returns HTTP 202. Invalid JSON, identifiers or filters return 400; domain validation returns 422; missing resources return 404; unexpected failures return 500. Error envelopes use `is_success:false` and a user-readable `message`.

PUT replaces editable fields: send the full desired resource, including completion, description, notes and links. Deleting a goal transactionally clears its links on child goals and tasks, preserving those records.

Calendars and history are client views of goal periods and task date/time fields. There are no dedicated calendar, scheduling, or completion endpoints.

## Local Flutter web client

The HTTP server permits CORS only from `http://localhost:8080` and `http://127.0.0.1:8080` with GET/POST/PUT/DELETE/OPTIONS and the Content-Type header. The default API bind remains `127.0.0.1:5100`. This unauthenticated local setup is not intended for public exposure.
