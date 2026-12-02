---
name: explain
description: "Explain a ticket, a document, a pull request or a domain term in plain language, with the surrounding context gathered first rather than asserted from memory. Also sizes work on request, and always when asked to plan it. Use when asked to \"explain ABC-123\", \"what does this ticket mean\", \"I don't understand this ticket/doc/PR\", \"explain <term> simply\", \"walk me through X\", \"plan ABC-123\", \"how big is this\", \"estimate this\", or \"how does this compare to what we have done\". Read-only: it writes nothing to the tracker or the forge, and when it plans work it offers to move the ticket rather than doing it."
---

# Explain something in plain language

The goal is an explanation a teammate new to the project could follow. Tickets and documents here
assume context (the specifications they lean on, linked tickets, the team's vocabulary), so gather
that context first, then explain. Never assert from memory what a linked ticket or a document says.
Go and read it: that is the verify-before-you-assert rule, and this skill is the place it is
cheapest to break.

## Audience

Default to **simple**: plain language, no unexplained jargon, no schema or code detail. If the
request says "technical" (`/explain ABC-123 technical`), add a short implementation section
(models, routes, integration points) after the plain-language part.

## Gathering, by input type

**A ticket:**

1. Read the issue and every comment, through the tracker rather than from memory:

   ```bash
   node "D:/tmp/zero-local/packages/procedures/scripts/tracker-write.cjs" <ticket> --show
   ```

   Comments often carry decisions that supersede the description. `--show` is the read that
   replaces an MCP `get_issue`, which echoes the whole issue into the context and is then re-read
   on every later turn of the session.
2. For each ticket the description leans on ("per ABC-1", "resolved on ABC-2"), read it and extract
   the one fact this ticket depends on. One line each is enough; do not explain the linked tickets
   in full.
3. If the description links a specification or a page, read the relevant section from the local
   checkout of the repository that holds it, `docs.homeOfRecord`. Pull first if the checkout might
   be stale.
4. Resolve unfamiliar terms from the team's own glossary and its decision pages
   (`docs.decisionsPath`) rather than defining them from memory. If a term is missing there, say so
   in the answer: it is a candidate addition, via a pull request.

**A file or a document:** read it fully, plus whatever it links that the confusing part depends on.

**A pull request:** read the description, the diff, and the ticket it names, then follow the ticket
steps above.

**A concept or a term:** start from the glossary and `docs.decisionsPath`, then the code or the
ticket where the concept is actually used.

## Output shape

Use these sections, in prose. Skip one only if it is genuinely empty.

- **What is this?** One short paragraph, no jargon.
- **Why does it matter?** The business consequence, especially anything load-bearing that the
  ticket states only indirectly.
- **What actually gets built?** The concrete deliverables, and what is explicitly out of scope or
  delegated to another ticket.
- **What is still undecided?** The open questions the ticket defers, and where they will be decided.
- **Terms used:** one-line definitions of the terms the explanation needed. This section matters
  most; jargon is usually the real blocker.

For a "technical" request, append **How it will be implemented** with the schema, the routes and
the integration detail.

## Estimating, on request and always as part of a plan

Triggers: "estimate", "how big is this", "how does it compare", and **any request to plan the
work**. A plan without a size is half an answer, and the size then has to be asked for separately
after the plan has been delivered. A bare explanation still does not need one, and volunteering it
there invites it to be quoted as a commitment.

### A plan is sized and test-first, without being asked

When the request includes planning the work, two things are part of the deliverable rather than
extras:

- **The estimate, rendered as a table with columns and rows, never as prose or a list.** One row
  per piece of the build; columns for the size, the named merged comparable, the risk, and the test
  that goes red first.
- **Every build step opens with its failing test**, per the agreements' build rule: write the test
  first, watch it fail. A plan step that does not say what goes red before the implementation is
  not finished. Documentation-only and config-only steps are exempt, and say so rather than leaving
  the cell blank.

### Read the code before you size anything

**The ticket describes intent. Only the code says what already exists.** A ticket that reads like a
one-line change is the normal shape of a large one, because the author was describing the outcome
rather than the work.

So before sizing, find the thing the change depends on and confirm it is there. One `grep` is
usually enough, and it is the single highest-value minute in the whole exercise. The shape to watch
for: a ticket proposing to extend a rule "the way we did it over there", where the signal that rule
needs has never reached this side of the code at all. The estimate then moves a size or two and
gains a schema decision that has to be made before anyone starts.

If you cannot confirm the dependency, say the estimate is conditional and name the condition.

### Size against work this team has shipped, and show it

Never abstract points, never hours. Size against a named, merged piece of work, and **show the
comparable so the reader can check the analogy rather than trust the conclusion**. An estimate that
cannot name one is a guess, and should say so.

| | Means | Anchor to something like |
| -- | -- | -- |
| XS | A predicate and its tests | A flag added to an existing script |
| S | One new rule or card on an existing path | A notification mirroring one that exists |
| M | A new input, or a new dimension on a shared table | A third slot in a config map, plus its picker and tests |
| L | Two surfaces, front and back | A settings screen with its routes and some thirty tests |

Pick the anchors from recent merged pull requests in the relevant repository rather than reusing
the ones above, which age. Say what was in the comparable ("routes, a page, 29 tests"), not just
its identifier. Where `tracker.estimateScale` has fewer or more values than four, the sizes are its
values and the anchors are still yours.

### Carry risk in the table, never as a footnote

Every row gets a risk cell: **what would make this bigger than the size says.** Not generic
caution, the specific thing. A missing signal, a shared table another consumer also reads, a job
already near its timeout, a known inconsistency next door that should be settled while someone is
in there. If a row genuinely has no risk, say "none" rather than leaving it blank, so the reader
can tell assessed from skipped.

### Value and urgency are two columns, not one

When sizing several items together, add business value (low / medium / high) and keep urgency
separate. They come apart often enough to matter: an alert about a limit nobody is near yet is high
value and low urgency in a launch month. Collapsing them pulls work forward for the wrong reason.

Ground value in a consequence, not an adjective. "Money out the door, recurring, on existing
volume" is a rating anyone can argue with. "High" alone is not.

### Say when value-per-effort disagrees with the delivery order

It frequently will, and the reader deserves to see it rather than infer it. Delivery order can
legitimately be driven by sequencing: something belongs before a switch is thrown, something
unblocks a design decision. When the cheapest-for-the-value item is not first, say which item value
alone would pick and why the order differs anyway.

## Offer to start the ticket, when the request was to plan the work

**Only when the request included planning it**, and only for a ticket. A bare explanation changes
nothing, and starting a ticket nobody asked to start is worse than leaving it alone.

Close the answer with one line offering it, naming the state the ticket is in now:

> ABC-123 is in `Todo`. Want me to move it to `In Progress`?

Then wait. This skill still writes nothing on its own; the offer is the whole change. A yes is what
makes it a write.

**Why it earns a line here.** Planning a ticket is the moment work on it starts, and the state lags
by however long it takes somebody to notice. A ticket can sit in `Todo` through the plan, the
build, the merge and the first verified run, and only move when a person points it out. The board
is what the rest of the team and the stakeholders read to know what is being worked on right now,
so a ticket silently under way is a board lying about capacity.

**Skip the offer when it is already started** (`tracker.activeStatus`, `tracker.handoverStatus`,
`tracker.approvalStatus` or any of `tracker.terminalStatuses`), when the plan concluded the ticket
is a question rather than a work order, and when the answer is that the work should not be done.
Say nothing in those cases rather than offering and then explaining why not.

## Rules

- Read-only apart from the one offer above, which asks and never acts. Never post a comment, edit a
  ticket or change a state without a yes that names it. That includes the estimate: put the size in
  the answer and let a person decide whether it goes on the ticket.
- If what you find contradicts the ticket (a linked ticket resolved differently, a page moved on),
  say so plainly in the explanation instead of papering over it.
- Do not pad. If the thing is genuinely simple, a short answer is the right answer.
