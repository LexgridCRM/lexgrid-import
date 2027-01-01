<picture>
  <source media="(prefers-color-scheme: dark)" srcset=".github/logo-dark.svg">
  <img alt="LexGrid" src=".github/logo-light.svg" width="220">
</picture>

# lexgrid-import

Check your data for a [LexGrid](https://lexgrid.io) import before you upload it.

Moving a firm from MyCase, Clio, PracticePanther, a spreadsheet or any other system works the same way. Put the data into LexGrid's CSV templates, run `lexgrid-import validate`, fix what it reports, then upload. The tool runs the same checks as LexGrid's import dry run, on your own machine. It makes no network calls, so client data stays local while you work on it.

```console
$ lexgrid-import validate -data ./import
[
  { "file": "contacts.csv", "row": 14, "column": "phone", "reason": "e164" },
  { "file": "notes.csv", "row": 9, "column": "matter_ref", "reason": "no matters row with ref \"m9\"" }
]
contacts.csv         1200 rows, 1199 valid
matters.csv          950 rows, 950 valid
notes.csv            18400 rows, 18399 valid
20550 rows, 20548 valid, 2 issues (metadata for team 12, exported 2026-12-01)
```

- [How an import works](#how-an-import-works)
- [Install](#install)
- [Commands](#commands)
- [The templates](#the-templates)
- [Rules for every file](#rules-for-every-file)
- [metadata.json](#metadatajson)
- [Uploading](#uploading)
- [Using it with an AI assistant](#using-it-with-an-ai-assistant)

## How an import works

There is no importer per app. LexGrid has one set of CSV templates, and the old data is converted into them.

1. **Set things up in LexGrid first.** Members, practice areas, sub practice areas, matter stages, offices, contact groups, event types, referral sources, industries and custom fields must exist before the import. The import never creates them. Anything missing except practice areas can be added in LexGrid's settings or through the API (`POST /v1/meta-fields/{type}` takes a list of up to 100 of one type, all or nothing; `POST /v1/meta-fields/office`, `POST /v1/custom-fields`, `POST /v1/members/invites`). An invited member has a user id only after they accept, so download `metadata.json` after they've joined. LexGrid title-cases names, drops emoji and keeps names unique regardless of case, so if your data says `litigation` and LexGrid has `Litigation`, use LexGrid's. Creating it again returns `409` with the existing id. Practice areas are Personal Injury, Immigration and `Other`. A firm's own case types are sub practice areas under one of them (`POST /v1/meta-fields/sub-practice-area` with `name` and `practiceAreaID`), like `Divorce` under `Other`.
2. **Download `metadata.json`** from LexGrid. It lists the ids of everything from step 1, and the members' emails.
3. **Fill the templates.** You, your IT team or an AI assistant convert the old export into the CSV templates, using the ids and emails from `metadata.json`.
4. **Check the files** with `lexgrid-import validate`, and fix what it reports.
5. **Upload.** Run a dry run first, then the real upload. The dry run runs the real import against the database and rolls it back. Valid rows are imported in the background. Bad rows are skipped and listed in a downloadable error file. The CSVs are kept in the firm's bucket under `imports`.
6. **Undo if needed, within 24 hours.** One action permanently deletes everything that import created. There's no trash for it.

## Install

**Download a binary** from the [latest release](https://github.com/LexgridCRM/lexgrid-import/releases/latest):

| System | File |
|---|---|
| Windows | `lexgrid-import_windows_amd64.exe` (`_arm64.exe` on ARM) |
| macOS, Apple Silicon | `lexgrid-import_darwin_arm64` |
| macOS, Intel | `lexgrid-import_darwin_amd64` |
| Linux | `lexgrid-import_linux_amd64` (`_arm64` on ARM) |

On macOS and Linux, rename it and make it executable:

```sh
mv lexgrid-import_darwin_arm64 lexgrid-import
chmod +x lexgrid-import
xattr -d com.apple.quarantine lexgrid-import   # macOS only: allow the unsigned binary to run
./lexgrid-import version
```

**Or install with Go** (1.25 or newer):

```sh
go install github.com/LexgridCRM/lexgrid-import@latest
```

**Try it** on the bundled example, which passes with no issues:

```sh
git clone https://github.com/LexgridCRM/lexgrid-import
cd lexgrid-import
go run . validate -data example
```

## Commands

### `template <dir>`

Writes the ten empty CSV templates (header row only) into `<dir>`. It refuses to overwrite files that are already there.

```sh
lexgrid-import template ./import
```

### `columns [-format md|json] [file]`

Describes every column: type, whether it is required, its rules, and what it points to. Give a file name to see only that one. `-format json` is easier for scripts and AI assistants to read.

```sh
lexgrid-import columns matters.csv
lexgrid-import columns -format json
```

The same reference is in [COLUMNS.md](skills/lexgrid-import/COLUMNS.md).

### `validate -data <dir> [-meta <path>] [-format json|csv]`

Checks every template CSV in `<dir>` against `metadata.json`.

| Flag | Meaning |
|---|---|
| `-data` | Folder with the filled-in CSVs. Files you have no data for can be left out. |
| `-meta` | `metadata.json`, or the folder that holds it. Defaults to the `-data` folder. |
| `-format` | `json` (default) or `csv` for the issue list. |

- **stdout:** the issues. Each one has `file`, `row`, `column` and `reason`.
- **stderr:** a summary of rows and valid rows per file.
- **Exit code:** `0` means no issues, `1` means issues were found, and `2` means the check could not run. For example, `metadata.json` is missing, or the folder has no template files.

Reading an issue:

- **`row`** counts CSV records. The header is row 1, so the first data row is row 2. `0` means the problem is with the whole file.
- **`column`** is the column at fault. It is empty when the whole row is unreadable.
- **`reason`** is a rule name, like `required`, `e164`, `max=50` or `oneof=…` (see [COLUMNS.md](skills/lexgrid-import/COLUMNS.md#template-columns)). Otherwise it is a sentence, like `no matters row with ref "m9"` or `"x@firm.com" is not a team member`.

It also flags problems that would make LexGrid reject the whole upload:

- a CSV in the folder that isn't a template name (rename `Contacts.csv` to `contacts.csv`);
- a file over 50 MB.

Keep only the files you'll upload in the `-data` folder, not the old export.

### `version`

Prints the tool version and the template version it checks against.

## The templates

One CSV per entity. Any file can be left out. Only these names are accepted:

| File | What it holds |
|---|---|
| `companies.csv` | Companies and organizations |
| `contacts.csv` | People |
| `leads.csv` | Leads (potential clients) |
| `matters.csv` | Matters (cases) |
| `matter_staff.csv` | Members working on a matter, with fee and primary flag. The primary member is the lead attorney, at most one per matter |
| `matter_parties.csv` | Contacts or companies on a matter, with their role (client, opposing party, insurer…) |
| `stage_history.csv` | Past stage changes of a matter |
| `tasks.csv` | Tasks, linked to a matter or a lead |
| `events.csv` | Calendar events |
| `notes.csv` | Notes. Call logs, texts and status updates from the old system can go here too. |

Every column, with its type and rules, is in [COLUMNS.md](skills/lexgrid-import/COLUMNS.md). A complete working set is in [example/](example); its files list every column, filled or not.

Not imported yet: documents, emails, billing (invoices, expenses, time entries, trust), and messages.

## Rules for every file

- **The first row is the header.** Column order doesn't matter. Unknown columns are an error. Optional columns can be left out.
- **Every row has a `ref`.** It is any text that's unique within its file, such as the old system's id. Keep refs the same if you convert again: LexGrid remembers them, which is what stops a re-upload from creating duplicates.
- **Rows link by ref, not id.** A child row points at its parent with `matter_ref`, `contact_ref`, `company_ref`, `lead_ref`, `task_ref` or `parent_company_ref`.
- **Members are given by email** in `created_by`, `assigned_to`, `completed_by`, `staff_attend` and `member`. The email must belong to a member in `metadata.json`. Suspended members are fine. For someone who isn't a member, leave the column blank and tag the row `author:<Name>` (who wrote it) or `staff:<Name>` (staff and assignees).
- **Every template has `tags`**, a `|`-separated list of up to 50 characters each.
- **Subtasks and reminders:** `tasks.csv` `subtasks` is the checklist, with `[x] ` in front of done items: `Call precinct|[x] Pay fee`. Tasks and events have `reminders`: `email` or `popup`, a space, then a timestamp, like `email 2024-03-31T09:00:00-05:00`.
- **Lookups are given by id** from `metadata.json`: `practice_area_id`, `sub_practice_area_id` (it fills in a blank `practice_area_id` and must belong to a given one), `matter_stage_id`, `stage_id`, `office_id`, `source_id`, `industry_id`, `group_ids` and `event_type_id`.
- **Dates:**
  - `date` columns (`date_of_birth`, `date_opened`, `due_date`…) take `2024-03-01`.
  - `timestamp` columns (`created_at`, `start_time`, `completed_at`…) take RFC 3339 with an offset, like `2024-03-01T09:00:00-05:00`.
- **Phones** are E.164, like `+12025550123`.
- **Lists** are separated by `|`, like `pi|auto` or `a@firm.com|b@firm.com`.
- **Booleans** are `true` or `false`.
- **Leave missing values blank.** Don't put in placeholder phones or emails.
- **Original timestamps are kept.** `created_at`, `updated_at` and `completed_at` are imported as given.

Rules that involve more than one column:

| File | Rule |
|---|---|
| `companies.csv` | A company can't be its own parent. |
| `leads.csv` | `lead_type` `contact` needs `first_name` and `last_name`; `company` needs `company_name`. |
| `matters.csv` | `date_closed` can't be before `date_opened`. |
| `matter_parties.csv` | Exactly one of `contact_ref` or `company_ref`. Role `other` needs `custom_role_label`. |
| `tasks.csv` | At most one of `matter_ref` or `lead_ref`. Status `completed` needs `completed_at`. |
| `events.csv` | `end_time` can't be before `start_time`. |
| `notes.csv` | Exactly one of `matter_ref`, `contact_ref`, `company_ref`, `lead_ref` or `task_ref`. |
| any | A row that points at a row with errors is flagged too, because its parent won't be imported. |

### Custom fields

Firm-specific fields go in a column named `cf.<key>`, like `cf.court`. Companies, contacts, leads and matters can have them. The key and type come from `customFields` in `metadata.json`, matched by `entity` (`company`, `contact`, `lead`, `matter`).

| Type | Value |
|---|---|
| `text` | Up to 2000 characters |
| `integer` | `42` |
| `float` | `12.5` |
| `bool` | `true` or `false` |
| `date` | RFC 3339 timestamp with offset, like `2024-03-01T00:00:00-05:00` (unlike date columns, a plain date isn't accepted here) |
| `dropdown` | Exactly one of the field's `options` |
| `checkbox` | One or more `options`, separated by `\|` |

## metadata.json

`metadata.json` describes your LexGrid firm's setup, so the files can be checked offline. It holds:

- **`templateVersion` and `teamID`:** which template version and which firm it belongs to.
- **`members`:** `email`, `userID` and `name` of every member.
- **Lookups**, each a list of objects with an `id`:
  - `offices`, `practiceAreas`, `referenceSources`, `industries`, `eventTypes` and `contactGroups` use `name`;
  - `subPracticeAreas` use `name` and `practiceAreaID`;
  - `matterStages` uses `stage`.
- **`customFields`:** `entity`, `key`, `label`, `type`, and `options` for dropdowns and checkboxes.

Get it from the Import page in LexGrid, or from the API ([below](#uploading)).

Download it again whenever the setup changes, for example after adding a member, stage or custom field. The tool rejects a `metadata.json` from a different template version.

## Uploading

Upload from the Import page in LexGrid, or with the API. Always run a dry run first.

The API is at `https://api.lexgrid.io/v1`, and its full reference, including errors, scopes and rate limits, is at [docs.lexgrid.io](https://docs.lexgrid.io). Authenticate with a LexGrid API key:

```sh
export LEXGRID_API_KEY=...
auth="Authorization: Bearer $LEXGRID_API_KEY"

curl -H "$auth" https://api.lexgrid.io/v1/import/metadata -o metadata.json

curl -H "$auth" https://api.lexgrid.io/v1/import \
  -F dryRun=true \
  -F file=@import/contacts.csv -F file=@import/matters.csv -F file=@import/notes.csv
```

Send one `file` part per CSV, named exactly like the template. Each file can be at most 50 MB, and each name can appear once. The response:

```json
{
  "success": true,
  "data": {
    "dryRun": true,
    "rows":      { "contacts": 1200, "matters": 950, "notes": 18400 },
    "validRows": { "contacts": 1199, "matters": 950, "notes": 18399 },
    "issues": [{ "file": "contacts.csv", "row": 14, "column": "phone", "reason": "e164" }]
  }
}
```

The dry run inserts every row inside a transaction and rolls it back, so it also reports clashes with records already in LexGrid, such as a matter with the same title and number, and `counts` shows what a real run would create. Nothing is stored.

Run it again with `dryRun=false` to import. The response then includes a `batchID`. Bad rows don't block the import: valid rows are imported and bad ones are skipped. A row whose parent was skipped is skipped too.

| Request | Purpose |
|---|---|
| `GET /v1/import/{batchID}` | Progress: `status` (`pending`, `running`, `completed`, `failed`, `undone`), `doneRows` of `totalRows`, and per-file `counts` of `created`, `skipped`, `failed` and `existing`. |
| `GET /v1/import/{batchID}/issues` | Every skipped or failed row as CSV: `file,row,column,reason`. |
| `DELETE /v1/import/{batchID}` | Undo, within 24 hours of finishing. Permanently deletes every row the import created, even ones edited since, plus its CSVs. Documents, claims, insurance and party links added to imported matters, contacts and companies go with them; notes, tasks and events attached to them stay as firm records. |

**Uploading again is safe.** Refs are remembered per firm. Rows already imported are counted as `existing` and skipped, so you can fix the rows that failed and upload the same files again without making duplicates.

**Imports are quiet.** Imported rows don't fire workflows, notifications, emails, calendar sync or activity entries, and the audit log gets one entry per import, not one per row. Contact details are still encrypted.

**No conflict checks on import.** Imported contacts, companies and leads are indexed, so records added later are checked against them. Imported records aren't checked against each other or against what was already there; refresh a record's conflict report to check it.

## Using it with an AI assistant

[skills/lexgrid-import/SKILL.md](skills/lexgrid-import/SKILL.md) teaches an AI assistant to do the whole conversion: inspect the old export, map it, write a conversion script, and loop on `validate` until the files are clean. The assistant needs access to the files and the ability to run commands, as a coding agent like Claude Code has.

- **Claude Code:** `cp -r skills/lexgrid-import ~/.claude/skills/`, then ask it to convert your export for LexGrid.
- **Claude apps:** upload `lexgrid-import-skill.zip` from the [latest release](https://github.com/LexgridCRM/lexgrid-import/releases/latest) as a custom skill.
- **Other assistants:** give it `SKILL.md` and `COLUMNS.md` as instructions, plus the recipe from `sources/` for your old system if there is one.

[sources/](skills/lexgrid-import/sources/README.md) holds recipes for specific systems: which files matter, how rows link, and the formats and values to map. MyCase has one so far. When the assistant converts an export from a system with no recipe, it writes one. Share it with us through the [Source recipe](https://github.com/LexgridCRM/lexgrid-import/issues/new?template=source-recipe.md) issue template, after checking that it holds no client data.

The API docs are built for assistants too: [llms.txt](https://docs.lexgrid.io/llms.txt) indexes every page, adding `.md` to any page URL returns it as markdown, and `https://docs.lexgrid.io/mcp` is a docs search MCP server.

Client data is confidential. Use an assistant your firm has approved for client data.

## Development

```sh
go test ./...
go run . columns > skills/lexgrid-import/COLUMNS.md   # after changing a template
```

The checks mirror LexGrid's server-side import validation. `scripts/sync-from-server.sh <lexgrid repo>` copies the server's importer package into `internal/importer`, regenerates `COLUMNS.md` and runs the tests. The tests fail if `example/` stops validating or `COLUMNS.md` is out of date.

To release, push a `v*` tag. GitHub Actions builds the binaries and the skill zip and attaches them to the release.
