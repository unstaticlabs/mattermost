# AGENTS.md

Explicitly import subdirectory instruction files that must always be in context:
@server/AGENTS.md
@e2e-tests/playwright/AGENTS.md

## Pull Requests

When creating a pull request, follow `.github/PULL_REQUEST_TEMPLATE.md` exactly:

- Remove all `<!-- -->` comments.
- Omit sections that are not applicable (Ticket Link, Screenshots) — do not write N/A, just remove the header.
- The `#### Release Note` header and its "```release-note" fenced code block **must always be present** (WITHOUT escaping the ``` characters). Write `NONE` if the change has no API, schema, UI, or breaking changes.

## Codex review

Codex reviews every pull request on its own. After each push, wait a few minutes for its review of
the current head, read every finding and check it against the code. Before merging, fix the ones that
are true; answer the others with the reason and resolve their thread. If no review comes, say so in
the pull request.

## Cursor Cloud Agents

Cursor Cloud Agents must follow `.cursor/AGENTS.md`, materialized by `.cursor/scripts/cloud-agent-start.sh`.

