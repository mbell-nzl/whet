# whet — Full Usage Reference

This document covers every command in detail. For an overview and quickstart
see the [README](../README.md).

---

## Quickstart

* `whet init --name "Your Name"`
* `whet --help`

Windows note: whet attempts to set the console output code page to UTF-8 at startup so unicode symbols render correctly. If you see mojibake (`Γ£ù` instead of `✗`), run `chcp 65001` before invoking `whet`, or set `[display].unicode = false` in your config.
PowerShell note: pipeline stages such as `Out-Host` can still preserve ANSI colour because they present as terminals to whet. If colour leaks into a PowerShell pipeline, set the `NO_COLOR` environment variable before invoking `whet` or set `[display].color = false` in your config.

## Managing People

### Add a person

```
whet person add --name "Alex Chen"
whet person add --name "Jane Smith" --relationship manager
whet person add --name "David Kim" --relationship skip-level
whet person add --name "Sam Torres" --role "Senior Engineer" --level IC4 --meeting-cadence fortnightly
```

Supported `--relationship` values: `report` (default), `manager`, `skip-level`, `peer`

Optional flags: `--role`, `--level`, `--start-date` (YYYY-MM-DD), `--next-meeting` (YYYY-MM-DD), `--meeting-cadence` (weekly, fortnightly, monthly, or an integer day count)

Notes:
- Only one `manager` is allowed.
- Use `whet init` to set up your own `self` record — `person add --relationship self` is not allowed.

### List people

```
whet person list
whet person list --include-inactive
whet person list --json
```

People are grouped by relationship type in stable order: reports, manager, skip-level, peers.

### View a person

```
whet person view self
whet person view "Alex Chen"
whet person view --json alex
```

`person view` resolves person references case-insensitively. Literal `self` always resolves to your self record. For names, whet tries an exact match first, then a unique partial prefix match. Ambiguous prefixes list candidates and unknown names show suggestions when close matches exist. Profiles also include grouped personal context plus a typed birthday when recorded.

### Update a person

```
whet person update alex --role "Senior Engineer" --level IC4
whet person update alex --relationship peer --next-meeting 2026-04-15 --meeting-cadence fortnightly
```

Supported update flags: `--role`, `--level`, `--relationship`, `--next-meeting` (YYYY-MM-DD), `--meeting-cadence` (weekly, fortnightly, monthly, or an integer day count)

### Archive a person

```
whet person archive alex
```

Archiving sets the person's status to `inactive` and retains their data. The `self` record cannot be archived.

## Personal Context

### Add personal context

```
whet context add alex --key hobby --value bouldering
whet context add alex --key hobby --value running
whet context add self --key birthday --value 04-15
whet context add alex --key birthday --value 1989-04-15
```

Adding another value to the same key appends it instead of replacing the earlier value. `birthday` is a typed key and accepts only `MM-DD` or `YYYY-MM-DD`.

### List personal context

```
whet context list alex
whet context list --json alex
```

Human output groups values under each key. JSON output returns the same grouped structure under `personal_context`.

### Remove personal context

```
whet context remove alex --key hobby --value bouldering
whet context remove alex --key birthday --value 1989-04-15
```

Removal targets one exact key/value pair at a time.

## Notes

### Add a note

```
whet note add --person alex --content "Strong launch leadership"
whet note add --person alex --content "Share this in the review packet" --category follow-up --visibility shareable
whet note add --person alex --content "Promotion evidence" --labels "promo, q2 , launch" --ref https://example.com/doc --ref https://example.com/pr
whet note self "Drafted my promotion packet outline"
```

`note add` accepts `--category` values `observation`, `win`, `concern`, `feedback`, and `follow-up`. Visibility defaults to `private` and also accepts `shareable`. Labels are supplied as a comma-separated `--labels` string with surrounding whitespace trimmed. Use repeatable `--ref` flags for zero or more reference URLs.

### List notes

```
whet note list --person alex
whet note list --person alex --json
```

`note list` resolves the person using the shared matcher and returns notes in reverse chronological order.
Human-readable note listings show a short ID prefix so you can follow up with `whet note view <short-id>` without switching to `--json`.

### View a note

```
whet note view <note-id>
whet note view --json <note-id>
```

`note view` accepts either a full note UUID or a unique short prefix from human output. It shows the full note content plus category, visibility, labels, and references. `person view` also includes a recent-notes timeline so recent activity stays visible in the profile.

### Search notes

```
whet note search "launch"
whet note search --person alex --label promo --category win --visibility shareable
whet note search --from 2026-01-01 --to 2026-03-31
whet note search --json launch --person self
```

`note search` uses full-text search for the optional free-text query and applies `--person`, `--label`, `--category`, `--visibility`, `--from`, and `--to` filters conjunctively. Filter-only searches are supported, dates use `YYYY-MM-DD`, and `--person` uses the same shared matcher as other person-aware commands, including literal `self`. Human-readable results include a short note ID plus reference count for follow-up.

## Initiatives

### Add an initiative

```
whet initiative add --title "Payments migration" --person alex --person jordan
whet initiative add --title "Self-serve onboarding" --person self --description "Drive the Q2 rollout"
```

Creating an initiative sets its status to `active` and links it to one or more persons. Person references use the shared matcher, including literal `self`. At least one `--person` is required. `--description` and `--start-date` (YYYY-MM-DD) are optional.

### List initiatives

```
whet initiative list
whet initiative list --person alex
whet initiative list --json
```

`initiative list` groups initiatives by status, shows a short ID for each item in human output, and includes `ended YYYY-MM-DD` when an initiative has an end date. `--person` filters to initiatives linked to that person.

### View an initiative

```
whet initiative view <initiative-id>
whet initiative view --json <initiative-id>
```

`initiative view` accepts either a full UUID or any unambiguous short prefix from human output. It shows the full initiative detail, including title, status, dates, linked persons, and the complete description when present.

### Update initiative status

```
whet initiative status <initiative-id> --status completed
whet initiative status <initiative-id> --status completed --end-date 2026-04-01
whet initiative status <initiative-id> --status paused
```

Supported `--status` values are `active`, `completed`, `paused`, and `abandoned`. `--end-date` is optional and uses `YYYY-MM-DD` format. `initiative status` accepts either the full UUID or a unique short prefix shown in human output.

### Link a person to an initiative

```
whet initiative link <initiative-id> <person>
```

Links an additional person to an existing initiative. Duplicate links are silently ignored. Human confirmation includes the linked person's name and the initiative title. `initiative link` accepts either the full UUID or a unique short prefix.

### Add a note linked to an initiative

```
whet note add --initiative <initiative-id> --content "Architecture decision captured"
```

A note linked to an initiative is automatically linked to all persons already associated with that initiative. Either `--person` or `--initiative` must be supplied.

`person view` includes all initiatives grouped by status in both human and JSON output.

## Goals

### Add a goal

```
whet goal add alex --title "Own Q3 roadmap"
whet goal add alex --title "Complete API design review" --description "Lead the review and capture follow-ups" --due 2026-04-10
whet goal add self --title "Complete certification" --due 2026-06-01
```

Goal creation defaults status to `open`. Due dates use `YYYY-MM-DD`, and person references use the shared matcher, including literal `self`. Human confirmations show the goal's short ID for follow-up commands.

### List goals

```
whet goal list alex
whet goal list self --json
```

Human output shows each goal's short ID, current status, due date, and due-state markers such as `approaching-due` or `overdue`.

### View a goal

```
whet goal view <goal-id>
whet goal view --json <goal-id>
```

`goal view` accepts either a full UUID or a unique short prefix. It shows the full goal details, including person, description, due date, and completion timestamp when set.

### Update goal status

```
whet goal status <goal-id> --status in-progress
whet goal status <goal-id> --status completed
whet goal status <goal-id> --status abandoned
```

Supported `--status` values are `open`, `in-progress`, `completed`, and `abandoned`. `goal status` accepts either a full UUID or a unique short prefix.

## Action Items

### Add an action item

```
whet actions add alex --description "Send promotion rubric"
whet actions add alex --description "Sam drafts post-mortem template" --owner-kind report --owner-person sam --due 2026-04-03
whet actions add self --description "Book team offsite venue" --owner-kind self
```

Action creation defaults status to `open` and source type to `standalone`. Supported `--owner-kind` values are `manager` (default), `report`, `self`, and `other`. `--owner-person` is required for `report`, optional for `other`, and not allowed for `manager` or `self`.

### Cross-person dashboard

```
whet actions
whet actions --by-person
whet actions --json
```

`whet actions` shows all open action items grouped by urgency in the order `overdue`, `due-soon`, then `no-due-date`. Human output includes each action's short ID plus ownership markers such as `[manager]`, `[self]`, or `[report: Sam Torres]` so follow-up commands stay in the default view. `--by-person` groups the same open items by person instead. Overdue items are flagged in both human and JSON output.

### Person-scoped actions

```
whet actions alex
whet actions self --json
```

Person-scoped action views use the shared person matcher, including literal `self`, and keep the same ownership markers as the cross-person dashboard.

### View an action item

```
whet actions view <action-id>
whet actions view --json <action-id>
```

`actions view` accepts either a full UUID or any unambiguous prefix. It shows the full action details, including person, owner, source, due date, and timestamps, while `--json` reuses the same object shape as `whet actions --json`.

### Update action status

```
whet actions status <action-id> --status completed
```

Supported `--status` values are `open` and `completed`. Setting an action to `completed` records `completed_at`. `actions status` accepts either a full UUID or a unique short prefix.

## Agenda Items

### Add a topic

```
whet topic add alex "Ask about roadmap priorities"
whet topic add self "Review quarterly goals"
whet topic add --json alex "Follow up on staffing"
```

`topic add` uses the shared person matcher, including literal `self`, and creates topics with status `open`.

### List topics

```
whet topic list alex
whet topic list --json alex
```

`topic list` shows open and deferred topics in oldest-first order. Human output includes a short ID, creation date, and a `[deferred]` marker for carry-forward topics.

### Raise or defer a topic

```
whet topic raise <topic-id>
whet topic defer <topic-id>
```

`topic raise` marks a topic as discussed so it no longer appears in default lists or prep. `topic defer` keeps it visible as a carry-forward item. Both commands accept either a full UUID or a unique short prefix.

## Meeting Templates

### List templates

```
whet template list
whet template list --json
```

`template list` shows every available template with its section count and a `[built-in]` marker for seeded defaults. Long descriptions are truncated in human output and returned in full with `--json`.

### View a template

```
whet template view default
whet template view --json career
```

`template view` shows the full template detail, including ordered sections and any section guidance text.

### Create and duplicate templates

```
whet template add --name "project-sync" --section "Wins" --section "Risks"
whet template add --name "manager-1-1" --description "Focused upward meeting" --section "Updates" --section "Asks"
whet template duplicate default --name "default-copy"
```

Template names are unique case-insensitively. New templates are user-owned, even when duplicated from a built-in template.

### Update template metadata

```
whet template update project-sync --name "project-sync-v2"
whet template update project-sync-v2 --description "Updated sync template"
```

Use `template update` to rename a template or change its description.

### Manage sections

```
whet template add-section project-sync-v2 --name "Next Steps" --after "Wins"
whet template rename-section project-sync-v2 --old "Next Steps" --new "Open Questions"
whet template move-section project-sync-v2 --name "Risks" --position 1
whet template remove-section project-sync-v2 --name "Open Questions"
```

Section names are matched case-insensitively within a template. Reordering always rewrites section positions to a stable 1-based order.

### Assign and delete templates

```
whet template assign alex project-sync-v2
whet template delete project-sync-v2
```

`template assign` uses the shared person matcher and replaces any previous default template for that person. `template delete` is blocked when the template is the last remaining template or is still assigned to one or more persons.

## Onboarding Templates

### List and view onboarding templates

```
whet onboarding template list
whet onboarding template list --json
whet onboarding template view new-grad
whet onboarding template view --json experienced-hire
```

`onboarding template list` shows the seeded default templates (`new-grad` and `experienced-hire`) plus any custom templates, along with milestone counts and a `[built-in]` marker for the seeded defaults. `onboarding template view` shows the full ordered milestone set with each milestone's short ID, title, category, expected day from start, and any milestone description so follow-up edit commands work without `--json`.

### Create and duplicate onboarding templates

```
whet onboarding template add --name "manager-ramp"
whet onboarding template add --name "manager-ramp" --description "Ramp plan for new line managers"
whet onboarding template duplicate new-grad --name "new-grad-copy"
```

Onboarding template names are unique case-insensitively. `onboarding template add` creates an empty custom template ready for milestone editing in the next step of the workflow, and `onboarding template duplicate` copies all milestone content and order from the source template into a new custom template.

### Update templates and manage milestones

```
whet onboarding template update new-grad --description "Graduate onboarding ramp"
whet onboarding template update new-grad --name "grad-ramp"
whet onboarding template milestone add grad-ramp --title "Meet buddy" --category "Relationships" --days 1
whet onboarding template milestone update <milestone-id> --title "Meet onboarding buddy" --sort-order 2
whet onboarding template milestone remove <milestone-id>
```

`onboarding template update` edits template metadata in place, including the seeded defaults. Milestone add, update, and remove all preserve deterministic ordering through the stored `sort_order` field. `milestone add` appends by default or inserts at `--sort-order`; `milestone update` accepts the full UUID or the short ID shown by `onboarding template view`; and negative day offsets or blank milestone titles are rejected with actionable errors.

### Assign, complete, and view onboarding plans

```
whet onboarding assign alex --template new-grad
whet onboarding complete alex <milestone-id>
whet onboarding complete alex <milestone-id> --note-id <note-id> --note-id <note-id>
whet onboarding view alex
whet onboarding view --json alex
```

`onboarding assign` resolves the person with the shared matcher, rejects `self`, requires the person to already have a stored `start_date`, and snapshots the template milestones into a person-specific active plan. Expected milestone dates are calculated from that stored start date, and later template edits do not mutate an already assigned plan. `onboarding complete` marks one plan milestone complete using the current completion timestamp and can link one or more existing notes through repeatable `--note-id` flags. `onboarding view` shows the latest onboarding plan for that person, including milestone short IDs, completion dates, linked-note counts in human output, and `linked_note_ids` in JSON. When the last pending milestone is completed, the plan status rolls up to `completed`.

## Meeting Records

### Author a meeting in your editor

```
whet meet alex
whet meet alex --from-prep
whet meet alex --date 2026-04-10
whet meet alex --from-prep --template career --date 2026-04-10
whet meet alex --template career --date 2026-04-10
```

`whet meet <person>` opens a temporary markdown draft in the configured editor. Editor resolution follows `editor.command`, then `$EDITOR`, then `$VISUAL`, then `vi`. Whet generates the draft from the resolved meeting template, waits for the editor to close, parses `##` section headings back into meeting content, and then records the meeting. If the markdown cannot be matched back to template sections, whet warns and saves the raw draft as an `observation` note labelled `meeting-import` instead of creating a meeting record.

Use `--from-prep` to seed the draft with a draft-only prep snapshot above the real meeting sections. The snapshot uses the same prep assembly as `whet prep <person>`, including onboarding progress when present, but it is not stored as a meeting section unless you intentionally copy parts of it into the actual `##` sections.

### Create a meeting record

```
whet meet create alex
whet meet create alex --date 2026-04-10
whet meet create alex --template career --date 2026-04-10
whet meet create --json alex --date 2026-04-10
```

`meet create` resolves the person with the shared matcher, resolves the template through the template service, snapshots the template sections into the meeting record, and creates empty meeting sections ready to fill in. When a person has a meeting cadence, whet recalculates `next_meeting_at` from the recorded meeting date plus that cadence, even if an older next-meeting date was already stored.

### List and view meetings

```
whet meet list alex
whet meet list --json alex
whet meet view <meeting-id>
whet meet view --json <meeting-id>
```

`meet list` shows meetings in reverse chronological order with a short meeting ID, the meeting date, the template name, and a `[summary]` marker when a summary has been recorded. `meet view` accepts either a full UUID or a unique short prefix and shows sections, summary, linked notes, and any open carry-over actions from the previous meeting.

### Update sections and summary

```
whet meet section <meeting-id> --name "Catch-up / Personal" --content "Discussed roadmap risks"
whet meet summary <meeting-id> --text "Aligned on Q2 priorities"
```

Section names are matched case-insensitively against the snapshotted section names stored on the meeting record.

### Create actions and link notes

```
whet meet action <meeting-id> --description "Send follow-up recap"
whet meet action <meeting-id> --description "Sam drafts summary" --owner-kind report --owner-person sam --due 2026-04-20
whet meet link-note <meeting-id> <note-id>
```

`meet action` creates a first-class action item with `source_type=meeting` and `source_id=<meeting-id>`. Owner defaults to `manager`, matching standalone actions. `meet link-note` accepts either a full note UUID or a unique short prefix and is idempotent.

## Prep Summaries

### Build prep for a report

```
whet prep alex
whet prep --json alex
```

`prep` supports all five relationship types and adjusts the sections accordingly:

- `report`: personal-context reminders, topics, latest meeting summary, open and in-progress goals, latest growth assessments, real onboarding progress when an active plan exists, open actions, active initiatives, recent notes, and the note-gap prompt
- `manager` / `skip-level`: topics, latest meeting summary, commitments, your own goals and recent self notes, the other person's recent notes, and growth or onboarding only when explicitly recorded for that person
- `peer`: topics, latest meeting summary, open actions, recent notes, and onboarding only when that person has an active plan
- `self`: your own open goals, open self actions, optional growth assessments, and recent self notes

When onboarding is present, human-readable prep groups pending milestones into `Overdue`, `Current`, and `Upcoming` buckets and `--json` returns the same structured onboarding summary with per-bucket milestone lists. If no active onboarding plan exists, the onboarding section is omitted.

## Status Dashboard

### Review cross-person status

```
whet status
whet status --by-urgency
whet status --json
whet status --json --by-urgency
```

`status` shows a cross-person dashboard with a dedicated self section first, followed by either relationship-grouped or urgency-grouped summaries for the rest of the active people in the system. Relationship view groups by reports, manager, skip-level, and peers. Urgency view groups by `needs attention`, `upcoming`, `on track`, and `not scheduled`. A past `next_meeting_at` is treated as stale scheduling: it renders as `meeting overdue since YYYY-MM-DD` in human output and moves that person into the `needs attention` bucket, while a missing next-meeting date still renders as `not scheduled`.

Each non-self summary includes the next meeting date when scheduled, overdue onboarding milestone counts when a person has an active plan with stale milestones, overdue goal and action counts, overdue commitments for manager-facing relationships, birthday reminders within 14 days, and note-gap prompts when the latest note is older than 30 days. `--json` returns the same dashboard as structured data with the self section kept separate from the grouped summaries.

## Web UI

`whet web` requires a populated database in the same way as `whet status` and other data commands. Run `whet init --name "..."` first and add people before starting the server.

`whet web` starts the local HTTP server on `127.0.0.1` and opens `http://localhost:4269` by default. Use `--port <n>` to override the port or `--no-open` for headless and scripted runs. A browser UI is planned for a future release. The server currently serves the JSON API backed by real database services.

### JSON API

All API endpoints are under `/api/`. All responses are `application/json`.
Use the full UUID from `GET /api/persons` for person paths. The CLI also accepts names and short IDs.

**Read endpoints** (all accept `GET`):

| Endpoint | Description |
|---|---|
| `GET /api/persons` | List all persons |
| `GET /api/persons/{id}` | Person profile |
| `GET /api/status` | Status dashboard |
| `GET /api/persons/{id}/notes` | Notes (filters: `since`, `until`, `category`, `visibility`) |
| `GET /api/persons/{id}/meetings` | Meeting history (newest-first) |
| `GET /api/persons/{id}/growth` | Growth profile |
| `GET /api/persons/{id}/onboarding` | Onboarding progress (`null` when no active plan) |
| `GET /api/persons/{id}/prep` | Prep view |

**Write endpoints** (frontend forms are planned for a future release):

| Endpoint | Method | Description |
|---|---|---|
| `/api/persons/{id}/notes` | `POST` | Create a note. Body: `{ "content": "...", "category": "...", "visibility": "...", "labels": [], "references": [] }`. Returns `201` with the new note and a `Location` header. |
| `/api/goals/{id}` | `PATCH` | Update goal status. Body: `{ "status": "..." }`. Returns `200` with the updated goal. |
| `/api/actions/{id}` | `PATCH` | Update action status. Body: `{ "status": "..." }`. Returns `200` with the updated action. |
| `/api/persons/{id}/growth/{dimension_id}/assessments` | `POST` | Record a growth assessment. Body: `{ "rating": 4, "note": "..." }`. Returns `201` with the created assessment. |

All write endpoints require `Content-Type: application/json` and enforce a same-origin CSRF guard when an `Origin` header is present.

## Growth Dimensions

### List growth dimensions

```
whet growth list
whet growth list --json
```

Lists all dimensions in sort order. Each row shows the dimension's short ID, scale range, name, optional group, and any configured level labels.

### Add a growth dimension

```
whet growth add --name "Technical Depth" --group "Technical Skills" --scale 1:5
whet growth add --name "Communication" --scale 1:4 --label "1=Developing" --label "4=Leading"
whet growth add --name "Risk Management" --group "Leadership" --scale 1:3 --description "Ability to identify and manage risk" --sort-order 10
```

`--scale` is required and uses `min:max` format with `scale_min < scale_max`. `--label` is repeatable and uses `level=text` format; each level must fall within the configured scale range. `--group`, `--description`, and `--sort-order` are optional.

### Update a growth dimension

```
whet growth update <dimension-id> --name "Technical Depth (revised)"
whet growth update <dimension-id> --scale 1:4 --label "1=Developing" --label "4=Leading"
whet growth update <dimension-id> --group "Engineering" --sort-order 2
whet growth update <dimension-id> --description "Updated description"
```

Any combination of `--name`, `--group`, `--description`, `--scale`, `--label`, and `--sort-order` may be supplied. When `--label` is provided all existing labels for the dimension are replaced. Scale and label validations apply as for `growth add`. Seeded dimensions are editable through this command, and `growth update` accepts either a full UUID or a unique short prefix.

### Delete a growth dimension

```
whet growth delete <dimension-id>
```

Removes a dimension that has no assessment records. Deletion is rejected when one or more growth assessments reference the dimension. `growth delete` accepts either a full UUID or a unique short prefix.

### Record a growth assessment

```
whet growth assess alex --dimension <dimension-id> --rating 4 --note "Stronger architecture framing"
whet growth assess self --dimension <dimension-id> --rating 3
whet growth assess alex --dimension <dimension-id> --rating 5 --json
```

`growth assess` resolves the person using the shared matcher, including literal `self`. `--dimension` accepts either the full UUID or a unique short prefix of a configured dimension; `--rating` must fall within the dimension's configured scale range. `--note` is optional. `--json` emits the recorded assessment as JSON.

### View a growth profile

```
whet growth view alex
whet growth view self
whet growth view alex --json
```

`growth view` shows the most recent assessment for each dimension plus earlier assessments as history. Person references use the shared matcher, including literal `self`. JSON output returns a `latest` array with the most recent assessment per dimension and a `history` array with prior assessments grouped by dimension.

## GROW Coaching View

### Build a read-only coaching document

```
whet grow alex
whet grow "Alex Chen"
whet grow --json alex
```

`grow` builds a read-only coaching document using the shared seeded `career` meeting-template content for the `Goal`, `Reality`, `Options`, and `Will` prompts. Person references use the same shared matcher as other person-aware commands, including literal `self` when needed.

The `Goal` section includes active goals plus the latest recorded growth assessments. The `Reality` section includes notes from the last 30 days, active initiatives, overdue actions, and active onboarding progress when a plan exists. `Options` and `Will` keep the built-in prompt text only and do not auto-populate additional hooks. `--json` returns the same ordered section structure as structured data.

## Export

### Export a person profile

```
whet export alex
whet export "Alex Chen" --format md
whet export alex --output alex-profile.md
whet export --json alex
whet export alex --handover
whet export alex --review
```

`export <person>` resolves the person using the shared matcher, including literal `self`, and emits a standalone profile document by default. The Markdown export includes the person's details, grouped personal context, growth assessments with dimension names, active goals, active initiatives, active onboarding progress, and the 20 most recent notes. Major sections use `##` headings so the document stays readable outside whet.

`--format md` is the supported document format for the profile export and is the default when omitted. `--output` writes the rendered document to a file instead of stdout. `--json` returns the same profile data as structured JSON, which is useful for downstream tooling or scripted checks.

Use `--handover` to generate a manager handover packet that keeps only `shareable` notes, plus feedback themes and working-style context that can safely be handed off to another manager. Use `--review` to generate a review-preparation document with note categories ordered as wins, feedback, concerns, observations, and follow-ups, plus goal history, growth trajectory, initiative outcomes, and an evidence section for notes with references. `--handover` and `--review` are mutually exclusive, and both support `--output` and `--json`.

### Export a full JSON backup

```
whet export --all
whet export --all --output whet-backup.json
```

`export --all` emits a full JSON backup of whet data for backup or migration. The payload includes versioned top-level arrays for people, notes, goals, actions, initiatives, meetings, growth data, onboarding data, and the supporting link tables needed for round-trip fidelity. Output is JSON even without the global `--json` flag, and `--output` writes the backup to a file instead of stdout.

Built-in seed data is excluded from the exported meeting templates, growth dimensions, and onboarding templates, along with their child sections, labels, and milestones. That keeps the backup portable without re-exporting data that `db.Seed()` recreates automatically on a fresh database.

## Import

### Import a full JSON backup

```
whet import --from whet-backup.json
whet import --from whet-backup.json --conflict overwrite
whet import --from whet-backup.json --dry-run
whet --json import --from whet-backup.json
```

`import --from <file.json>` restores data from the versioned JSON format produced by `whet export --all`. The import runs in dependency order so people are restored before linked notes, goals, initiatives, meetings, growth data, onboarding data, and the supporting link tables used for round-trip fidelity.

Conflict handling is controlled by `--conflict`:

- `skip` is the default. Existing records keep their current values and only new records are inserted.
- `overwrite` updates existing records when the imported primary key already exists.

Use `--dry-run` to validate the file, check for collisions, and print the per-entity inserted / skipped / updated counts without writing any rows. Warnings are printed to stderr for skipped rows with missing parents and for any built-in seed rows that somehow appear in the backup. `--json` returns the same import summary as structured JSON.

### Import historical notes

```
whet import notes alex --from alex-notes.md
whet import notes "Alex Chen" --from alex-notes.md --dry-run
whet --json import notes alex --from alex-notes.md
```

`import notes <person>` parses markdown history into private `observation` notes for that person. It treats `##` headings as note dates when the heading matches one of these formats: `YYYY-MM-DD`, `DD/MM/YYYY`, `Month DD, YYYY`, or `DD Month YYYY`. Bullet points and paragraphs beneath each dated heading become individual notes. `--dry-run` shows what would be imported without writing notes.

When a heading is not a recognized date, whet imports that heading's content as one note using the source file's modification date and prints a warning to stderr. If the file has no recognizable `##` headings at all, whet falls back to importing the whole file as one note with the file modification date.
