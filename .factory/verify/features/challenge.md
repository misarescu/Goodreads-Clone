# Reading challenge

Why it matters: lets a user set a yearly reading goal and see progress against it.

## Journey 1: view the challenge [read-only]

1. Click **Challenge** as the verify user (see README).
2. Expect heading **<current year> reading challenge**. Either "You have not set a goal for <year> yet." with a "Books to read in <year>" field and "Set goal" button; or a ring "finished/goal", "X of Y books", a schedule line ("N books ahead of schedule", "N books behind schedule" or "On schedule"), and **Finished this year** listing "<title> by <author> <date>" or "No books finished yet this year."

## Journey 2: set a goal [writes]

1. In "Books to read in <year>" enter `0` and click "Set goal"; expect "The goal must be a whole number from 1 to 1000."
2. Enter `12`, click "Set goal".
3. Expect the ring to show `<finished>/12` and "<finished> of 12 books".
4. Click **Home**; expect "<finished> of 12 books read in <year>".
Note: the page shows the form only when no goal exists, so if a goal already exists only the first journey applies; do not overwrite someone's real goal. No UI delete.
