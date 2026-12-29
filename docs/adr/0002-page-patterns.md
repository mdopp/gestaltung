# ADR 0002 — The patterns every family page is built from

Applies when you build or change a page a family member sees, in the Homes app
(`mdopp/homes-android`) or in Homes' web pages, or when you are about to add a
box, a chip, a corner radius, a heading size or a colour to one.

- **Status:** accepted, 2026-12-26 (the owner, after a page showing each pattern: „Die Muster sollen ab
  jetzt gelten.“, and for the app's other parts and the web pages too). Derived from the app's
  „Hören“ (4.1.43-dev.1047) and from the prototype of the head.
- **Deciders:** the owner (mdopp)

## Context

ADR 0001 gave every program the same colours. It says nothing about how a page
is put together, so pages still differ: the app has two heading sizes for the
same thing (`Text.Homes.Seite` 30sp, `Text.Homes.Headline` 22sp), most of its
settings screens wrap everything in cards, and Homes' web pages use more than
ten different corner radii. The owner opens pages from icons on the home screen
as often as from Homes' start page, and wants to see each time that he is in Homes.

## Decision

1. **Head.** Opened from outside (an icon, a link), a page begins with the mark,
   „Homes“, a green line and the page's name, centred, the line in the optical
   middle of the two names. Scrolling shrinks it to one row: the mark turns into
   the area's sign at the top left, the name beside it, then the field. It snaps
   to one of the two, never rests between them. Opened from Homes, it starts small.
2. **One field, the plus inside it.** Searching and adding share one surface. No
   second button beside it. A page with nothing to search or add has none.
   Searching works the same everywhere (owner, 2026-12-26): the magnifier at the
   start, the hint says what can be found, what is found takes the page's place
   while typing, an emptied field brings the page back. Upper case, umlauts and
   a part of a word are enough. No „Suchen“ button. Nothing found is one sentence
   in that place. Only a search that asks a service on the internet waits for Enter.
3. **Parts of a page are words in a row,** the shown one in ink with a short
   accent line below, the others muted. No chips, no segmented control. At most
   five. They stay in sight while scrolling.
4. **Rows have no boxes.** A picture or sign, a name, at most one muted line, at
   most one or two actions at the end. Space separates them, not lines.
5. **A card is for one thing you act on:** a device you switch, a question you
   answer, the one offer on top. Never a wrapper around a section or a list.
6. **Things with a picture stand in a row that runs to the screen's edge,** so the
   cut one says that there is more; the section's arrow opens all of them.
7. **Every colour has one job.** Accent (orange): here you can do something, or
   this is chosen. The area's colour: where you are, in its sign only. Green: Homes
   itself. The colours of a cover or photo: the content, as a glow behind it. Status
   colours: only a status. Everything else is ink, muted and the ground.
8. **Three shapes.** 16 for fields, cards and pictures, 12 for what is small or
   inside another, round for people, bands and the play button. No other radius.
9. **Type.** Name of the page 30, section 22, name of a thing 17, line below it
   15, small print 13; „Homes“ in the large head 36 to 40. Bold for names only.
10. **Space** in steps of 8, 12, 16, 24, 32; 24 at the screen's sides. What belongs
    together stands closer than what does not.
11. **A message is said once, where it happened.** Good news goes by itself after a
    few seconds; a problem stays, in one sentence with the next step. An empty part
    says what will stand there, or is not there at all.
12. **What you need all the time is at the bottom:** what plays, the main button of a
    form. It reaches the screen's edge; its buttons stay clear of the home gesture.
13. **A favourite is a star, everywhere** (owner, 2026-12-27: it should be done
    the same way everywhere, with a star for example). The empty star at the end
    of a row or beside a name makes the thing a favourite, the filled one in the
    accent takes it back; one tap, said at once, and the row's own tap does what
    it always does. No heart, no check mark, no separate mode for choosing. The
    word is „Favoriten“. A favourite stands at the top of its page or on the
    start screen, and the page says so where it is empty.
14. **Holding a thing offers what else can be done with it,** the same in every
    list: favourite or not, onto the phone's home screen, everything about it.
    What lands there already knows its thing, nothing is picked again. A tile or
    a page that has only the home screen to offer asks for that at once. Held is
    never the only way (ADR 0003 §6).
15. **Everything exists once** (owner, 2026-12-27: „Es gilt immer: single source
    of truth“). The same thing looks and works the same wherever it stands: one
    search field, one sheet from below for every question and choice, one list
    of the speakers, one word for one thing („Fertig“, „Schließen“). Who needs
    it a second time uses the first one and extends it there; a page has no
    back arrow of its own beside the phone's. Each program checks what a
    program can check (the app's `scripts/einmal.py`, Homes' `ratchet.py`); a
    copy written differently is found by looking for the existing one first.
16. **What looks like a part is one** (owner, 2026-12-28: „Warum öffnet
    Automatisierungen in einem neuen Fenster statt als Tab wie es angezeigt
    wird?“). A word in the row of parts (rule 3) changes what stands below it;
    head, row and scrolled place stay, and back leaves the page, not the part.
    What opens a page of its own is a row with an arrow or a button.
17. **Where a thing comes from is where it goes.** What is opened from the
    bottom edge (what plays, a sheet) comes up from there and goes down again;
    every other page comes from the side. Back leads to where one was: from an
    icon on the home screen to the home screen, never through Homes' start page.
18. **A sheet scrolls first and closes second** (owner, 2026-12-28). Pulled down
    in the middle of its content it scrolls up; only at its top does it close.
    It opens at its full height, not half.

19. **One way to add.** Where things can be searched and added, the plus stands in
    the field and opens a page or a sheet with a field for the name, a link works in
    the same field. Where nothing is searched, one button under the thumb does it.
    Never both, never a second button for the same thing further down.
20. **One row of controls.** The field first, the parts below it, the sign for the
    order at the parts' end. What is shown once is not shown again beside it.
21. **A sheet is a menu or a question.** A menu is rows, each with its sign and a
    name, and has no filled button. A question is one sentence and at most two
    buttons, the one that does it filled, the other quiet. Nothing on a page or
    sheet has two filled buttons.
22. **What takes away stands last,** apart and in the warning colour, and asks once,
    the same way everywhere. „Rückgängig“ where that is possible is better than a
    question.
23. **„›“ leads to a page, „▸“ unfolds here.** „›“ stands only where rows that lead
    somewhere and rows that do not stand together.
24. **The name says what is inside,** on the tile, the head and the button that
    leads there: the same word. What is new or waits is on top.
25. **One sign for one kind of thing,** wherever it stands; a thing without a
    picture shows its kind's sign, never an empty square.
26. **Buttons and headings are written like sentences,** never in capitals.
27. **Text from elsewhere names its source** with a link to the original.
28. **A decision says the benefit first.** Its title is what the person gains or
    loses; version, number and service are one quiet line below. Who asks and
    whether it can be taken back is said on the card, not behind „Mehr“.
29. **One room's page, whatever shows it.** A tablet and an e-reader have the same
    tabs with the same words in the same order, always at the same place, and the
    same parts from the top. More room shows more at once, it never moves a tab or
    renames one. What a device cannot do is left out, not replaced (owner,
    2026-12-29: „Können wir Tablet und Kobo nicht näher zusammen bringen vom
    Design?“). `displays.json` is the one place that says it; Homes (the e-reader's
    picture) and the app (the tablet) each test their own page against it.
30. **The bottom of a room's page says the one thing that counts now, large.** One
    of two, in this order: the next timer, what plays; with neither, nothing, and the
    page has the room. The weather is a sign and the degrees in the head, where the
    room's name was; it opens today, tomorrow and the week, also when somebody asks
    the voice for it (owner, 2026-12-29: „den namen des raums brauchen wir nicht. Dort
    könnte man dann wieder gut das wetter darstellen“). The timer
    always stands at the same height; what plays beside it is a thin line above
    it, without buttons. It is read from two metres: digits over a centimetre
    high, one thing to press. What plays stays there on its own page too, with
    the volume above it and above that the chapters, the songs or the choice
    (owner, 2026-12-29: „der nächste timer ist immer sehr klein, obwohl er doch
    gerade sehr wichtig ist“). The room's own lamps, blinds and plugs are a tab;
    doors, garage and locks are never on a display.

The app checks 16 to 18 on its real screens (`ReiterTest`, `KopfTest`,
`scripts/einmal.py`): a rule without a check is a wish.

**The walk.** Rules 19 to 28 come from the first walk through every page (owner,
2026-12-28: „so etwas ist wirklich wertvoll. Wie stellen wir sicher dass so etwas
regelmäßig passiert und zwar in dieser Qualität?“). What a program can count, it
checks at every change; what is illogical needs eyes on all pages at once. So on the
first of every month, and before a fixed version of the app is tagged, all pages of
the app and of Laib are laid side by side and asked the same questions (laib
`werkstatt/guide/skills/rundgang`). The owner gets every finding with a proposal,
without a limit; nothing is rebuilt before his yes. What he accepts becomes a rule
here and, where a program can hold it, a check; a page he looked at and kept is
noted, so it does not come back.

Exceptions are content: a calendar colour the person chose, a chart's series, a map.

## Consequences

- Tokens to add here before the pages move: the areas' colours (today only in the
  app's `colors.xml`, and not yet checked for the light theme), the three radii and
  the type sizes above. ADR 0001's contrast test covers the new colours too.
- `components.css` gets the head, the field, the parts and the row; `.card` stays
  for rule 5 and `.pill` for a status only.
- Pages move one area at a time, each with pictures for the owner first: Hören,
  Sehen, Einkauf, then the app's other screens, then Homes' web pages. A page that
  has not moved is no mistake; a new page follows the rules from the start.
- Settings screens lose most of their cards and become rows under section names.
