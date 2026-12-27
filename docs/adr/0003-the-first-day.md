# ADR 0003 — Every page works for somebody who sees it for the first time

Applies when you build or change anything a family member or a guest uses:
a page, a feature, a permission, an empty list, a gesture.

- **Status:** proposed, 2026-12-27. The owner on the guided start for new
  members of the household: it should become part of the core of the
  development and a design guideline, not a page of its own.
- **Deciders:** the owner (mdopp)

## Context

The guided first run was drafted once as a separate page with four steps
(homes#425, homes-android#314, 2026-11-30, never merged). Within a month it
no longer matched the app. A tour beside the product gets old with every
change; what a page says about itself changes together with the page.

## Decision

1. **One way in.** A new person scans one code or taps one link. It carries
   everything Homes needs to know; nobody types an address or picks a server.
   The first screen greets by name and shows something that already works.
2. **One step at a time.** What still has to be set up stands in „Für dich“,
   the most useful one first, never as a list of tasks. „Später“ is always there.
3. **A permission is asked where it is needed first,** with the reason in one
   sentence before Android's own question. A no leaves the rest working, and
   the page says how to change one's mind.
4. **An empty part says the first step and has the button for it.** This
   sharpens pattern 11 of ADR 0002.
5. **Something new is said once, at its place:** one sentence, gone after the
   first use or a tap. No tour, no overlay, no help page.
6. **No gesture is the only way.** What a long press or a swipe does can also
   be reached by something visible.
7. **Only what works for this person is shown.** A guest, a member and an
   admin see the same pages with fewer or more parts, never a locked door.

## How it is held

- A new or changed page has a test and a picture of its first day: a new
  account, nothing in it, no permission given. The picture is in the pull
  request, beside the one with content.
- The guest's and the member's first day are run through from the code to the
  first useful tap before a release that touches them. The count of taps is
  written down and does not grow without a reason.
- `AGENTS.md` of Homes and of the app name this record under their rules.

## Consequences

- homes#425 and homes-android#314 are closed; their parts are built anew inside
  the pages they belong to: the way in, „Für dich“, the empty parts.
- Existing pages are checked once against 1 to 7; what falls short is fixed
  area by area, as with ADR 0002.
