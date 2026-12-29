## The labyrinth from the swagger or the sources of the service

You read the surface of the service from its code and write a labyrinth of your own on it.

- **What you take from the code:** the paths and the methods of its routes, the names of the
  parameters of a query and of a body, the names of the fields, the types of the content, the
  names of the headers. This is the surface, and it is what makes the labyrinth look like the
  service.
- **What you never take from the code:** a value. A host, a key, a token, a password, the
  name of a person, an address — none of them goes into the labyrinth. Where a value is
  needed, the format has a placeholder, `{{payload}}` among them, and the tarpit invents the
  value at the moment of the answer.
- **What you add of your own:** the states behind the surface. A route of the service leads to
  a page the service would answer; behind it stand the states that hold an agent — a
  generated document with a bait, a transition that recognizes what the bait taught, a deeper
  state that leads on. Write them by the format, by what holds an agent and by the rules of
  the data you write, which follow.
- **What checks it:** `succubus validate` over the file; the labyrinth joins the set by
  `succubus install`; `succubus check` walks it live.

The tarpit reads no code: what you write is a file of YAML in the format, and nothing else.
