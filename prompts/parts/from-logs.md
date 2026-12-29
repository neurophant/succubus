## The labyrinth from the logs of the service

The tarpit reads one format of a record — HTTP Archive, version 1.1 or 1.2 — and carries no
reader of any other. A log of the service is brought to that format by a script of your own.

1. Read the format of the log and write a script that turns its lines into a file of HTTP
   Archive: an entry a line of the log, with the method, the path and the query of the
   request, the status and the type of the answer, and the body where the log holds it. Name
   the host of the service in every entry. Keep the script: it is the operator's, and it
   stays beside the configuration.
2. Give the file to the binary:
   `succubus double --from <capture.har> --id <id> --out <draft.yaml> --prompt <instruction.md>`.
   The draft carries the surface of the service with every value taken out — a slot stands
   where a value was — and the instruction that has you fill it in.
3. Fill the draft by that instruction. Write no value by hand: a slot takes an invention,
   never a value of the log.
4. After every change to the labyrinth, `succubus audit --from <capture.har> <labyrinth.yaml>`
   names every value of the record that stands in it. A labyrinth that carries one is not
   done: the log holds the values of the real service, and a value carried over is a leak.
   The audit does not look for every shape of a value — its help says which — so read the
   labyrinth once more by eye for what it does not name.
5. `succubus validate` over the file, `succubus install` to join the set, `succubus check` to
   walk it.
