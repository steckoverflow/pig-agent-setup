---
description: List my open Jira issues as a markdown table, ordered by priority and board
argument-hint: "[extra JQL filters]"
---

Use the Jira MCP tools to list my open issues. Do not summarize my request back to me; just do it.

## 1. Find the issues

Run a JQL search (e.g. `jira_search`) for all issues assigned to me that are open (not resolved), and fetch every page of results until there are none left. Query by status *category*, never by status name — names differ per Jira instance and an unknown name makes the search fail:

```jql
assignee = currentUser() AND statusCategory != "Done"
```

If additional filters were requested, fold them into the JQL as extra `AND` conditions:

<extra-filters>$ARGUMENTS</extra-filters>

If the JQL fails, retry using status categories instead of status names: `statusCategory != "Done"` (categories are "To Do", "In Progress", "Done").

## 2. Build the table

Render ONE markdown table with these columns, in this order:

| Key | Summary | Status | Priority | Board |

- Key: the issue key as a markdown link, e.g. `[DDM-123](https://jira.digital.ingka.com/browse/DDM-123)`
- Summary: the issue summary, truncated to 60 characters with `…` if longer
- Board: the board the issue belongs to; if board info is not available, use the project key
- Do not truncate or rephrase summaries otherwise

Sort the rows by priority, highest first (Blocker, Highest, High, Medium, Low, Lowest; unknown priority last), then by board, then by key.

## 3. Wrap up

After the table, print one line: the total number of open issues and how they split across boards.

## Rules

- Never include issues whose status category is "Done" (or that are otherwise closed/resolved).
- Never include issues not assigned to me unless I explicitly ask (an extra JQL filter counts as asking).
- The table must be valid markdown and the links must use the full browse URL for this instance.
- If there are no open issues, say so instead of printing an empty table.