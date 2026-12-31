# MyCase

Checked against a full MyCase data backup from October 2026. Check each point against the export you have.

## Export

The backup is a folder of CSV files, one per record type. They're UTF-8 with a byte order mark, and cells can span several lines, so read them with a real CSV parser.

Skip these, because the templates don't take what's in them:

- `emails.csv`: it can be several GB. Don't open it.
- `messages.csv` (client portal messages), `documents.csv`, `invoices.csv`, `invoice_discounts.csv`, `expenses.csv`, `flat_fees.csv`, `time_entries.csv`, `trust_activities.csv` and `account_activities.csv`.

## Files

| MyCase file | Template | Id column |
|---|---|---|
| `people.csv` | `contacts.csv`, plus `notes.csv` from `:Notes` | `MyCase ID` |
| `companies.csv` | `companies.csv`, plus `notes.csv` from `:Notes` | `MyCase ID` |
| `cases.csv` | `matters.csv`, `matter_staff.csv` and `matter_parties.csv` | `MyCase ID` |
| `case_stages.csv` | `stage_history.csv` | none |
| `leads.csv` | `leads.csv` | none |
| `tasks.csv` | `tasks.csv` | `Mycase Id` |
| `events.csv` | `events.csv` | `MyCase ID` |
| `notes.csv` | `notes.csv` | none |
| `call_logs.csv`, `status_updates.csv`, `text_messages.csv` | `notes.csv`, named `Call log`, `Status update` or `Text message` | none |
| `lawyers.csv` | none | The firm's staff. Use it to map staff names to member emails. |
| `locations.csv` | none | The firm's offices. Match them to `offices` in `metadata.json`. |

Prefix refs with their file, like `case-12345678` and `person-12345678`, so ids from different files never clash. For files with no id column, make the ref a hash of the whole row, like `note-` plus the first 12 hex characters of its SHA-1. Notes can repeat exactly, so add `-2`, `-3` to repeats in file order.

## Links

- **Rows point at a case by its name, not its id.** `tasks.csv`, `events.csv`, `notes.csv`, `case_stages.csv`, `status_updates.csv` and `text_messages.csv` use `Case Name`, and `call_logs.csv` uses `Case/Potential Case`. They match `Case/Matter Name` in `cases.csv`. Build a name-to-id map from `cases.csv`, and check first that no two cases share a name. If some do, ask the user.
- **People and companies point at cases by id.** `Case Link IDs` in `people.csv` and `companies.csv` lists the `MyCase ID`s of their cases, separated by commas, sometimes with a trailing comma. Each pair becomes one `matter_parties.csv` row.
- **Party roles are in `cases.csv`.** `Contacts` lists everyone on the case, one per line, as `Name (Role)`. Lines whose name is in `lawyers.csv` are staff, not parties. For the rest, match the name to a person linked through `Case Link IDs` and map the role: `Client` → `client`, an adjuster → `insurer`, anything else → `other` with a `custom_role_label`. Confirm the role mapping with the user.
- **Staff are names, not emails.** `Lead Attorney`, `Originating Attorney`, `Created By`, `Assigned By`, `Assigned To` (comma-separated) and `Completed By` hold staff names. Map each to a member email through `lawyers.csv` and `metadata.json`. `Lead Attorney` becomes the `matter_staff.csv` row with `is_primary` true, and `Originating Attorney` another row.

## Formats

- **Dates** are `MM/DD/YYYY`. `Created Date` in `people.csv` and `companies.csv`, and `Added Date` in `leads.csv`, are `MM/DD/YY`.
- **Timestamps** look like `2017-11-06 07:59:48 -0800`. Rewrite them as RFC 3339: `2017-11-06T07:59:48-08:00`.
- **All-day events,** where `All day` is `true`, have plain dates in `Start Time` and `End Time`.
- **Booleans** are `true` and `false`.
- **Phones** come as `(718) 555-0100`, `(718)555-0100` or `718-555-0100`. Fax cells sometimes have text around the number.
- **Notes are HTML** (`<p>`, `<br>`, `<ul>` and `<li>`, `<strong>`, `<a>`). Turn them into plain text, keeping line breaks, list items and link URLs.
- **Contact notes** sit in `:Notes` in `people.csv` and `companies.csv`, several entries in one cell, separated by a line of `--------`. Make each entry its own `notes.csv` row, with `contact_ref` or `company_ref`.

## Values

| Column | MyCase | Template |
|---|---|---|
| `Billing Type` | `Contingency`, `Flat Fee`, `Hourly`, `Mixed` | `contingency`, `flat`, `hourly`, `mix` |
| `Billing Type` | `Not Specified` | `unknown` |
| `Billing Type` | `Pro Bono` | No match. Ask the user. |
| `Case Stage` | `Not Specified` | Blank `matter_stage_id`. It means no stage. |
| `Case Closed` | `true`, with a `Closed Date` | `date_closed` from `Closed Date` |
| `Case Closed` | `true`, with no `Closed Date` | See [No column for it](../SKILL.md#no-column-for-it). |
| tasks `Status` | `complete`, `incomplete` | `completed`, `incompleted` |
| tasks `Priority` | `High`, `Medium`, `Low`, `No Priority` | `high`, `medium`, `low`, `none` |
| `Conflict Check Notes` | `No Conflict Check Notes` | Skip it. It's boilerplate. |

- Stage names are the firm's own and often start with emoji. LexGrid drops emoji, so check for collisions, as [Missing lookups](../SKILL.md#missing-lookups) says.
- `Practice Area` is the firm's own text. Map it to LexGrid's fixed list.
- `Contact Group` in `people.csv` maps to `group_ids` by name.
- Leads' `Current Status` has MyCase's own words, like `Pending`. Map them with the user.
- `Subtasks` in `tasks.csv` is only a count like `2/3`. The subtasks themselves aren't in the export, so tell the user.

## Custom fields

- In `cases.csv`, every column after `Conflict Check Notes` is a case custom field.
- In `leads.csv`, they're prefixed `Case Custom Field: ` for the potential case and `Contact Custom Field: ` for the person.
- In `people.csv`, the contact custom fields are plain columns between `Case Link IDs` and `Created Date`. Some match template columns, like a social security number (`ssn`) or the language spoken (`language`).

PI firms keep SOL dates and insurance details (carrier, claim number, adjuster) in case custom fields. See [No column for it](../SKILL.md#no-column-for-it).

## Gotchas

- `Archived` on people, companies, tasks and events means hidden in MyCase, not deleted. See [No column for it](../SKILL.md#no-column-for-it).
- Many tasks have no `Due Date`. Leave it blank.
