# Source recipes

A recipe describes one system's export: which files matter, how rows link, the formats, and the values that need mapping. If there's a recipe for the user's old system, read it before you survey the export. It saves most of the discovery work.

| System | Recipe |
|---|---|
| MyCase | [mycase.md](mycase.md) |

A recipe is a head start, not the truth. Exports change between versions and firms, so check each point against the files in front of you, and trust the files when they differ.

## Writing one

When there's no recipe for the old system, write one as you work, in `sources/<system>.md`, using the outline below. At the end, give it to the user and suggest they share it with LexGrid by opening an issue at https://github.com/LexgridCRM/lexgrid-import/issues/new?template=source-recipe.md, so the next firm starts from it. Don't post it yourself.

A recipe holds only facts about the system's export format:

- file names and column names;
- value formats, like `MM/DD/YYYY` or `2017-11-06 07:59:48 -0800`;
- the system's own fixed values, like its task status words or billing types.

It never holds client data or the firm's own setup: no names, case titles, note text, phone numbers, emails or ids, and none of the firm's stage, office or group names. Use made-up examples.

### Outline

1. **Export:** what the export looks like, and which files to skip and why.
2. **Files:** each export file, the template it becomes, and its id column.
3. **Links:** how rows point at each other.
4. **Formats:** dates, timestamps, booleans, phones and rich text.
5. **Values:** the system's fixed values and their template values, including pseudo-values that mean "none".
6. **Custom fields:** where they are and how to spot them.
7. **Gotchas:** anything else that cost you time.
