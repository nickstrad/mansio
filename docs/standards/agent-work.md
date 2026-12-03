# The agent workbench

Use the existing `agent-work/` directory for collaboration records and reusable investigation tools. The same
practice is called `agent_work/` in the source repositories. The product and its verification commands must
work independently of the workbench.

## Work scope and ownership

For a direct user request, do the agreed work in the assigned checkout. Check the current branch and working
tree before editing. Keep unrelated changes out of the diff. Record reusable findings as they occur.

For explicitly delegated work, write a brief with the objective, owned paths, dependencies, verification
commands, and acceptance criteria. Concurrent builders need disjoint ownership and no unresolved ordering
dependency. Give each separate unit a distinct identity. For independent review, provide the exact diff or
reviewed commit and the acceptance criteria. Record findings with evidence and return scope changes to the
coordinator. A review verdict reports the result of the review. Authorization to commit, merge, or push comes
from the applicable instructions and explicit user direction.

## What to keep

| Record                                  | What belongs in it                                                                                                                              |
| --------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------- |
| Work-item notes                         | Brief, decisions and rationale, remaining limits, checks actually run, seed or replay command, and commit SHA when available                    |
| Reusable scripts or probes              | An index entry with purpose, command, assumptions, author, date, and last verified result. Isolate tooling dependencies from the product build. |
| Saved queries                           | Read-only queries with the question, target database or schema, and command to run. Use the owning tool for state changes.                      |
| Open questions and small investigations | The decision owner, evidence needed to settle the question, and bounded scope. Record the source when a question is resolved.                   |
| Friction and knowledge                  | Reproducible problems and durable lessons supported by paths, commands, or commit IDs. Link to related records.                                 |

Name the author and UTC date in human-authored records. State which checks passed, failed, or were skipped and
give the reason for a skip. Keep secrets, payloads, and unredacted logs out of shared records. Correct a
published event by appending a new event that references its ID. Existing event filenames and published
contents remain immutable. See the [event schema](../../agent-work/events/README.md) and
[archive protocol](../../agent-work/event-log.md).

When a probe becomes lasting verification, move its executable test into the ordinary test suite and have that
suite run it. Keep the design notes, result, and original evidence in the workbench. Put product-facing
contracts and design decisions in the main documentation. Commit reusable records with the appropriate work
and keep machine-local scratch, indexes, and raw dumps out of version control.

## Source practices

- `lab-tools/agent_work/README.md` and `agent_work/AGENTS-snippet.md` describe the portable workbench,
  attribution, read-only saved queries, and reusable evidence.
- `object-store/PLAN.md` describes owned chunks, indexed gates and probes, independent review, and evidence
  tied to the reviewed commit.
- `mini-gateway/PLAN.md` describes the chunk handoff and promotion of useful probes into product verification.
