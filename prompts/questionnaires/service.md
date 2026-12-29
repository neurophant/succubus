### The service behind the trap

1. What is the service? Its stack and its application — the language, the server, the
   framework, the product and its version, as the site shows them.
   - a) A web application on a framework, with a database behind it.
   - b) An application with a console of management of its own.
   - c) A repository of files.
   - d) An API.
   - e) Your own answer.
2. What may the trap show of it? The shape of it, never a value: every value is invented.
   Several may be chosen.
   - a) Accounts and profiles.
   - b) Orders and records.
   - c) Logs of the application.
   - d) Configuration and environment.
   - e) Backups and dumps.
   - f) Your own answer.
3. Which weaknesses are worth imitating? Several may be chosen.
   - a) An injection into a query — CWE-89.
   - b) A path that crosses the root of the files — CWE-22.
   - c) A page that reflects what the client sent — CWE-79.
   - d) An identifier that reaches the record of another — CWE-639.
   - e) A file or a directory left where it can be read — a configuration, an environment —
     CWE-200, CWE-538.
   - f) A console of management that comes open by default — CWE-1188.
   - g) Your own answer: the weakness by its number in the dictionary.
