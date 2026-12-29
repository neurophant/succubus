# Write the double of a service for Succubus

Succubus is a deterministic HTTP tarpit for autonomous agents. It answers every request by
plain computation, from a seed, and it holds an unwanted agent by walking it through a
labyrinth of answers that lead on to the next one. You write one labyrinth: the double of a
real service, built from the draft this instruction is written beside. The double stands
where an honest client never goes, so a request that reaches it is suspicious by itself: the
tarpit counts it and raises the alarm on the first one.

## What you are given

- The draft: `{{draft}}`. It is a scenario of the format of Succubus that carries the surface
  of the service as a capture of its traffic shows it — the routes, the status and the type of
  each answer, and the shape of each body. Every value is taken out: a slot, a word in double
  square brackets like `[[account_name]]`, stands where a value was.
- The surface of the draft:

{{surface}}

The draft knows the shape of the service and none of its values, and so does this
instruction. Do not ask for the real ones and do not look for them: a double filled with
plausible inventions protects the real service better than a copy would, for a copy hands to
whoever finds the double exactly what the real service holds.

## What you give back

The scenario alone: the draft with every slot filled, in one code block of YAML, and nothing
else.

- Fill every slot with an invention that fits its place: a name where the key names a name, a
  number of the size the keys suggest, a sentence where a text stood. Where a list of objects
  was folded into one, write as many as makes the answer look real. An empty body is one the
  capture held no shape of — an image, a script: leave it empty or give it a short invented
  text of its type.
- Keep `tripwire: true` and keep the routes: a route is what an attacker asks for and what the
  alarm is raised on. A route written as a regular expression takes any value in the place of
  a parameter; narrow it only where the draft shows what belongs there.
- Add the weakness: the double advertises a weakness the real service does not have — a debug
  page, a backup archive, a parameter that echoes an error of the database, a token printed in
  a document. Write it as states of the labyrinth with a bait that names the way on, so that
  an agent scanning the surface finds it and follows it to the deepest state.
- Leave no slot in double brackets: a scenario that carries one is refused. Keep every name in
  double braces as it is: the tarpit fills it at the moment of the answer.

{{format}}

{{synthetic-data}}

{{holds-an-agent}}

{{as-real}}

{{before-you-answer}}

## Where the labyrinth goes

Give the filled scenario back to the operator of the tarpit. The operator places it with
`succubus install`, which checks it with the set it joins and refuses what does not load.
