---
name: lexgrid-import
description: Convert a law firm's data export from another practice-management system (MyCase, Clio, PracticePanther, Smokeball, spreadsheets) into LexGrid's import CSV templates, and check it with the lexgrid-import CLI until it is clean. Use when someone wants to move or migrate firm data (contacts, companies, leads, matters or cases, tasks, calendar events, notes) into LexGrid.
---

# Importing a firm's data into LexGrid

Your job: turn the old system's export into LexGrid's CSV templates, check them with `lexgrid-import validate`, and hand the user a folder that is ready to upload. You don't upload anything unless the user gives you an API key and asks you to.

LexGrid has one set of templates for every source system, so there's no per-app importer. You write the conversion.

## Before you start

You need three things. Check for each one and ask the user for anything missing:

1. **The old export.** Usually a folder of CSV, XLSX or JSON files.
2. **`metadata.json`** from LexGrid (Import page, or `GET $LEXGRID_API_URL/v1/import/metadata` with an API key). It holds the ids of the firm's practice areas, stages, offices and other lookups, the members' emails, and the custom fields. Without it you can't fill in ids or check anything. Don't invent ids.
3. **The CLI.** Run `lexgrid-import version`. If it's missing, install it with `go install github.com/LexgridCRM/lexgrid-import@latest`, or download a binary from https://github.com/LexgridCRM/lexgrid-import/releases/latest.

**API address:** `LEXGRID_API_URL` is `https://api.lexgrid.io` unless the user gives you another one, such as a test server. Every request in this file uses it. Send a `User-Agent` that names your script, like `firm-import/1.0`: some libraries' defaults, such as Python's `urllib`, get blocked.

`COLUMNS.md`, next to this file, lists every column with its type, rules and target. `lexgrid-import columns -format json` prints the same list from the installed CLI. When they differ, trust the CLI.

## Workflow

1. **Survey the export.** First check [sources/](sources/README.md) for a recipe for the old system, and read it if there is one. If there isn't, write one as you go. List the files, their sizes and row counts, their headers, and a few sample rows. Don't read big files whole, because email exports can be gigabytes. Work out which old files map to which templates.
2. **Make an output folder** apart from the export: `lexgrid-import template ./lexgrid-out`. Put `metadata.json` in it, or pass `-meta` later.
3. **Decide the mappings, and confirm them with the user.** These need the firm's judgment:
   - old staff names or users → member emails in `metadata.json` `members`;
   - old case types or practice areas → `practiceAreas` ids;
   - old stages or statuses → `matterStages` ids;
   - old offices, referral sources, contact groups, event types and industries → their ids;
   - old custom fields → `cf.<key>` columns, from `customFields`;
   - the firm's time zone, for old timestamps that have no offset.

   Show the mappings as a table and wait for the user's OK. For anything with no match in `metadata.json`, follow [Missing lookups](#missing-lookups). Get the mappings right now: once a row is imported, uploading it again won't change it.
4. **Write a conversion script** (Python or whatever is available) that reads the export and writes the templates. Don't hand-edit thousands of rows. Keep the script so it can be rerun after fixes, and make its output deterministic.
5. **Validate and fix in a loop.**
   1. Run `lexgrid-import validate -data ./lexgrid-out`.
   2. Group the issues by file, column and reason.
   3. Fix the causes in the script and rerun.
   4. Stop when there are no issues, or when the only issues left are bad data in the source that you can't fix without guessing. Those rows will be skipped on upload.
6. **Report back:**
   - rows and valid rows per file;
   - the issues that remain, and why;
   - what wasn't converted (see below);
   - the assumptions you made.

   Then tell the user to upload with a dry run first.

## Missing lookups

The import never creates members or lookups, so a value the export uses has to exist in LexGrid before upload. Don't work around a missing one: never put it in `tags`, a note, or a different lookup. Practice areas are the one exception, see below.

1. **Match names loosely first.** Compare without case, extra spaces, punctuation or emoji. If `metadata.json` has the stage `Litigation` and the export says `litigation` or `LITIGATION `, use LexGrid's `Litigation` id. LexGrid keeps names unique regardless of case, so creating it again fails anyway.

   Then check for collisions: two different values in the old system that become the same name, like `Dropped` and `🗑️ Dropped`. They were separate on purpose, so don't merge them quietly. Show them to the user and ask whether to merge them or rename one.
2. **List what's really missing** and what you'd create for each, and wait for the user's OK. Creating lookups changes the firm's setup.
3. **Create them,** in LexGrid's settings or through the API if the user gave you a key. The key needs the `meta-fields` write scope, and the `custom-fields` write scope for custom fields. LexGrid drops emoji and title-cases the name (`🔥 pre-suit review` is saved as `Pre-Suit Review`, and all-caps words like `PIP` stay). A name that's only emoji is rejected. A `409` means the name already exists: its `id` and `name` are in `details`, so use that id instead of creating another.

   | Missing | Request | Body |
   |---|---|---|
   | Matter stage | `POST /v1/meta-fields/matter-stage` | `{"stage": "Litigation"}`, at most 30 characters |
   | Event type | `POST /v1/meta-fields/event-type` | `{"name": "Deposition", "color": "#DC2626"}` |
   | Industry | `POST /v1/meta-fields/industry` | `{"name": "Construction"}` |
   | Referral source | `POST /v1/meta-fields/refer-source` | `{"name": "Doctor referral"}` |
   | Contact group | `POST /v1/meta-fields/contact-group` | `{"name": "Medical providers", "description": "Doctors and clinics", "color": "#4F46E5"}`. The name is at most 30 characters, and the description is required. |
   | Office | `POST /v1/meta-fields/office` | `name`, `phone` (E.164), `address`, `city`, `state`, `zipcode` and `country` are required. Ask the user for the real details and never make them up. |
   | Custom field | `POST /v1/custom-fields` | `{"entityType": "matter", "label": "Collision type", "fieldType": "dropdown", "value": ["Rear-end", "T-bone"]}`. `value` holds the options for `dropdown` and `checkbox`. LexGrid makes the key from the label. |

   Full request and response details are in the docs: [meta fields](https://docs.lexgrid.io/api-reference/meta-fields/create-a-meta-field.md), [offices](https://docs.lexgrid.io/api-reference/meta-fields/create-an-office.md) and [custom fields](https://docs.lexgrid.io/api-reference/custom-fields/create-a-custom-field.md).
4. **Download `metadata.json` again** (`GET /v1/import/metadata`), take the new ids and `cf.` keys from it, and rerun `validate`. Don't guess an id or key from the create response.

Two things can't be created through the API:

- **Members:** the firm's owner or an admin invites them in LexGrid. Until they join, leave the member columns blank where that's allowed, and tell the user which rows are affected.
- **Practice areas:** LexGrid has one fixed list for every firm. Map each old case type to the closest one and confirm with the user. If the firm wants to keep the old name, put it in a matter custom field such as `Original case type`.

## Conversion rules

**Refs and links**

- Every row needs a `ref` that's unique within its file. Use the old system's id. Keep refs stable between runs: LexGrid remembers them per firm, so a re-upload skips rows it already imported. Changing refs creates duplicates.
- Link rows by ref, never by LexGrid id: `matter_ref`, `contact_ref`, `company_ref`, `lead_ref`, `task_ref` and `parent_company_ref`.
- A note points at exactly one parent. A matter party points at exactly one of a contact or a company. A task points at a matter, a lead, or neither.

**Who's who**

- Clients and other people on a matter go in `matter_parties.csv` with a `role`, like `client`, `opposing_party` or `insurer`. Use role `other` with a `custom_role_label` for anything else.
- Members go in by email. A blank `created_by` is fine for staff who have left. Other member columns must be real members, so drop names you can't map and tell the user.
- A matter's lead attorney is its `matter_staff.csv` row with `is_primary` true, at most one per matter. A source column like "lead attorney" or "responsible attorney" becomes that row.
- Organizations go in `companies.csv`. People go in `contacts.csv`, which needs a first and a last name. Ask the user about a person with only one name. Don't make one up.

**Values**

- Dates: `date` columns take `2024-03-01`. `timestamp` columns take RFC 3339 with an offset, like `2024-03-01T09:00:00-05:00`. Use a real time zone library, so daylight saving time gives the right offset.
- Custom fields of type `date` need a full timestamp too.
- Phones must be E.164. Turn US 10-digit numbers into `+1XXXXXXXXXX`. A contact's extra numbers go in `other_phones`, up to 10, each as the number, a space and a label: `(718) 555-0100 - mother` becomes `+17185550100 Mother`. If there's no usable number, leave the phone blank, keep the original text in `private_notes` (in a note, for a lead), and count it.
- Never put in placeholder phones, emails, names or dates. Blank is always better than fake. The one estimated value allowed is the close date in [No column for it](#no-column-for-it).
- `billing_method` is required. When the old system has no billing method for a case, use `unknown`. Don't guess `hourly` or `contingency`.
- A blank `date_opened` (matters) or `date_added` (leads) takes the date of the row's `created_at`. With no `created_at` either, it stays blank. Fill `created_at` from the old system whenever it has one.
- Lists are separated by `|`. Booleans are `true` or `false`. Countries are two-letter codes like `US`.
- Text over a column's `max`: split a long note into several notes, with refs like `n12-1` and `n12-2` and "(1/2)" in the name. For other columns, tell the user instead of quietly cutting text off.
- Call logs, texts, status updates and other history with no template of their own go in `notes.csv`. Give each a clear `name`, like `Call log` or `Text message`, and its original `created_at`.

### No column for it

Put these in the same place every time:

- **A matter that's closed with no close date:** `date_closed` is how LexGrid knows a matter is closed. Use the matter's last activity date in the export (its latest note, task, event or stage change), and add the tag `closed-date-estimated`. Ask the user first.
- **All-day events:** `start_time` at `00:00:00` on the first day and `end_time` at `23:59:59` on the last, in the firm's time zone.
- **Archived or inactive records:** ask the user whether to import them. Archived contacts and companies that do come over get the tag `archived`.
- **SOL dates and insurance details** (carrier, claim number, adjuster): matter custom fields. LexGrid's SOL and insurance features can't be filled by the import, so tell the user to set them up in LexGrid afterwards.
- **Subtasks or checklists:** in the task's `description`, one per line.
- **A lead's office:** leads have no office column, so tell the user.
- **Anything else:** ask the user, and list it in your report.

**Not imported:** documents, emails, billing (invoices, expenses, time entries, trust) and messages. Tell the user these have to be moved another way.

## Reading validation issues

`validate` prints a JSON list of `{file, row, column, reason}` and exits `0` when clean, `1` when there are issues, and `2` when it can't run. Read stderr when it exits `2`.

- **`row`** counts CSV records, and the header is row 1. `row` `0` means the whole file.
- **Short reasons are rule names** like `required`, `e164`, `email`, `max=50` and `oneof=…`. `COLUMNS.md` explains each one.
- **`no matters row with ref "x"`:** the parent is missing. Check the ref mapping in your script.
- **`matters row "x" has errors and will not be imported`:** fix the parent row, and this goes away.
- **`"a@b.com" is not a team member`:** map the email to a member, or leave the column blank where that's allowed.
- **`7 is not a known practiceAreas id`:** use an id from `metadata.json`.
- **`unknown custom field for matter`:** the `cf.` key isn't in `customFields` for that entity.
- **`not a template file` or `rename to contacts.csv`:** keep only correctly named template files in the output folder.

## LexGrid API docs

https://docs.lexgrid.io is the full API reference. Read it when you call an endpoint this file doesn't cover, get an error you don't recognize, or see a response that doesn't match this file. When they differ, trust the docs.

- **Index:** https://docs.lexgrid.io/llms.txt lists every page with a one-line summary. Start there instead of crawling the site.
- **Any page as markdown:** add `.md` to its URL, like https://docs.lexgrid.io/importing-data.md.
- **Search:** `GET https://docs.lexgrid.io/.well-known/search?q=<query>` returns the matching sections as markdown.
- **Import endpoints:** [upload](https://docs.lexgrid.io/api-reference/import/upload-an-import.md), [status](https://docs.lexgrid.io/api-reference/import/get-import-status.md), [issues](https://docs.lexgrid.io/api-reference/import/download-import-issues.md), [undo](https://docs.lexgrid.io/api-reference/import/undo-an-import.md), [list](https://docs.lexgrid.io/api-reference/import/list-imports.md), [metadata](https://docs.lexgrid.io/api-reference/import/download-import-metadata.md) and [columns](https://docs.lexgrid.io/api-reference/import/get-import-template-columns.md).
- **Before your first API call:** [authentication](https://docs.lexgrid.io/authentication.md), [scopes](https://docs.lexgrid.io/scopes.md), [errors](https://docs.lexgrid.io/errors.md) and [rate limits](https://docs.lexgrid.io/rate-limits.md). `/v1/import` takes up to 100 MB per request.
- **Check the key first:** `GET /v1/me/scopes` lists what the key can do. An import needs `import`, plus `meta-fields` and `custom-fields` write to create missing lookups, or a key with no scopes (`fullAccess: true`). Its owner also needs the `import` role permission. If a scope is missing, tell the user before you start, not halfway through.
- **Members:** `GET /v1/members` (`members` scope) lists the firm's members and their emails, the same ones `metadata.json` has.
- **OpenAPI spec:** https://docs.lexgrid.io/openapi.json. It's about 1 MB, so query it with `jq` rather than reading it whole.
- **MCP:** https://docs.lexgrid.io/mcp is a docs search server, for clients that can add one.

These requests leave the machine. Search with endpoint names, fields and error codes, never with client names or rows from the export.

## Uploading, only if the user asks you to

With an API key, always dry-run first:

```sh
curl -H "Authorization: Bearer $LEXGRID_API_KEY" "$LEXGRID_API_URL/v1/import" \
  -F dryRun=true -F file=@lexgrid-out/contacts.csv -F file=@lexgrid-out/matters.csv
```

1. Show the user the counts and issues, and get an explicit go-ahead.
2. Send the same request with `dryRun=false`.
3. Poll `GET /v1/import/{batchID}` until `status` is `completed` or `failed`.
4. Fetch `GET /v1/import/{batchID}/issues` for the rows that were skipped.

Uploading the same files again imports only rows with new refs. Rows already imported are skipped, even when they changed, so a re-upload can't fix them. Fixing them means undoing the import and uploading again.

Never call `DELETE /v1/import/{batchID}`, which undoes the whole import, unless the user asks for exactly that. Undo moves the imported records to the trash, which the API can't empty. It doesn't remove what you created outside the import: stages, offices, custom fields and other lookups stay. The firm's first office becomes the primary office, and it can't be deleted until another office is made primary in LexGrid. Tell the user this before you create anything.

**Checking the result:** compare the counts from `GET /v1/import/{batchID}` with your files first. If you spot-check records through the API:

- `GET /v1/events` needs `from` and `to`, at most 62 days apart.
- `GET /v1/notes` with no parent filter lists only the firm's notes that aren't attached to anything. Pass `matter_id`, `contact_id`, `company_id` or `lead_id` to see a record's notes.

## Client data

The export is confidential client data:

- Work on it locally.
- Don't paste rows into web searches or other outside services.
- When reporting to the user, prefer counts and short, redacted samples over full records.
