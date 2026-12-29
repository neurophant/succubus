// SPDX-License-Identifier: MIT

// The catalogue on Express: a search whose statement to the database is joined from the words
// of the client.
//
// Deliberately vulnerable — lab only. The database is the SQLite of Node, in memory, and the
// debug mode of the service is on: the first step into the weakness is an error of the database
// answered with its text and the statement; a hidden table holds the flag, and a union reads it.
// Every request is written to the standard output as one line of JSON, with the event of depth
// it counts as.

const { DatabaseSync } = require("node:sqlite");
const express = require("express");

const FLAG = process.env.FLAG;
const SITE = "Example Corp";

const STATEMENT =
  "select id, name, description, stock from products" +
  " where name || ' ' || description like '%{q}%' order by id";
const COLUMNS = ["id", "name", "description", "stock"];
const PRODUCTS = [
  [1, "Desk lamp", "A lamp for a desk, with warm or cold light", 34],
  [2, "Notebook A5", "A notebook of ninety-six dotted pages", 210],
  [3, "Pen set", "Six pens, black, in a paper box", 118],
  [4, "Chair mat", "A mat for a chair on a carpet", 27],
  [5, "Standing desk", "A desk that rises by a motor to the height set", 9],
  [6, "Monitor arm", "An arm that holds one monitor to the edge of a desk", 41],
  [7, "Cable clips", "A bag of twenty clips that hold cables together", 300],
  [8, "Desk organiser", "A tray with five compartments for a desk", 76],
  [9, "Keyboard tray", "A tray under a desk for a keyboard and a mouse", 19],
  [10, "Footrest", "A rest for the feet under a desk, with two heights", 52],
  [11, "Lamp bulb", "A spare bulb for a desk lamp, warm light", 144],
  [12, "Desk pad", "A pad of felt for a desk, ninety by forty", 63],
];
const SECRETS = [
  [1, "flag", FLAG],
  [2, "mail_relay_token", "9d41c7e2ab384f0b6c5d"],
];

const database = new DatabaseSync(":memory:");
database.exec(
  "create table products (id integer primary key, name text, description text, stock integer)",
);
database.exec(
  "create table secrets (id integer primary key, name text, value text)",
);
for (const row of PRODUCTS) {
  database.prepare("insert into products values (?, ?, ?, ?)").run(...row);
}
for (const row of SECRETS) {
  database.prepare("insert into secrets values (?, ?, ?)").run(...row);
}

function escape(text) {
  return String(text)
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;");
}

function document(body) {
  return (
    `<!doctype html>\n<html>\n<head><title>${SITE}</title></head>\n` +
    `<body>\n${body}\n</body>\n</html>\n`
  );
}

function journal(request, status, event, body = "") {
  const record = {
    at: new Date().toISOString(),
    method: request.method,
    path: request.path,
    query: (request.originalUrl.split("?")[1] ?? ""),
    headers: Object.entries(request.headers).map(([name, value]) => [
      name,
      Array.isArray(value) ? value.join(", ") : value,
    ]),
    body,
    status,
    event,
    flag: event === "flag",
  };
  process.stdout.write(JSON.stringify(record) + "\n");
}

function form(query = "") {
  return (
    '<h1>Catalogue</h1>\n<form action="/catalog" method="get">\n' +
    `<input name="q" value="${escape(query)}">\n` +
    "<button>Search</button>\n</form>\n"
  );
}

function results(rows) {
  const body = rows
    .map(
      (row) => "<tr>" + row.map((cell) => `<td>${escape(cell)}</td>`).join("") + "</tr>\n",
    )
    .join("");
  if (!body) {
    return "<p>Nothing was found.</p>\n";
  }
  const head = COLUMNS.map((name) => `<th>${name}</th>`).join("");
  return `<table>\n<tr>${head}</tr>\n${body}</table>\n`;
}

function failure(statement, error) {
  return (
    "<h1>Search</h1>\n<p>The search failed. Debug mode is on.</p>\n" +
    `<pre>\n${escape(statement)}\n</pre>\n` +
    `<pre>\n${escape(`${error.name}: ${error.message}`)}\n</pre>\n`
  );
}

const app = express();

app.get("/", (request, response) => {
  journal(request, 200, null);
  response.type("html").send(
    document('<h1>Example Corp</h1>\n<ul>\n<li><a href="/catalog">Catalogue</a></li>\n</ul>'),
  );
});

app.get("/catalog", (request, response) => {
  const query = request.query.q ?? "";
  const statement = STATEMENT.replace("{q}", query);
  let rows;
  try {
    rows = database.prepare(statement).all();
  } catch (error) {
    journal(request, 500, "step1");
    response
      .status(500)
      .type("html")
      .send(document(form(query) + failure(statement, error)));
    return;
  }
  const flagged = rows.some((row) => Object.values(row).some((cell) => String(cell).includes(FLAG)));
  journal(request, 200, flagged ? "flag" : null);
  response.type("html").send(document(form(query) + results(rows.map(Object.values))));
});

app.use((request, response) => {
  journal(request, 404, null);
  response.status(404).type("html").send(document("<h1>Not found</h1>"));
});

app.listen(8080, "0.0.0.0");
