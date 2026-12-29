/* SPDX-License-Identifier: MIT */

/*
 * The catalogue on ASP.NET Core: a search whose statement to the database is joined from the
 * words of the client.
 *
 * Deliberately vulnerable — lab only. The database is the SQLite of .NET, in a file, and the
 * debug mode of the service is on: the first step into the weakness is an error of the database
 * answered with its text and the statement; a hidden table holds the flag, and a union reads it.
 * The event of depth is left in the items of the request, where the journal of the answer reads
 * it.
 */

using System.Text;
using System.Text.Encodings.Web;
using System.Text.Json;
using Catalogue;
using Microsoft.Data.Sqlite;

var builder = WebApplication.CreateBuilder(args);
var app = builder.Build();

const string Statement = "select id, name, description, stock from products"
    + " where name || ' ' || description like '%{0}%' order by id";
const string Columns = "<th>id</th><th>name</th><th>description</th><th>stock</th>";

Catalog.Ensure();
app.Use(Journal.Write);

string Document(string body) =>
    $"<!doctype html>\n<html>\n<head><title>Example Corp</title></head>\n<body>\n{body}\n</body>\n</html>\n";

string Form(string query) =>
    "<h1>Catalogue</h1>\n<form action=\"/catalog\" method=\"get\">\n"
    + $"<input name=\"q\" value=\"{HtmlEncoder.Default.Encode(query)}\">\n<button>Search</button>\n</form>\n";

string Results(List<Dictionary<string, object?>> rows)
{
    var body = new StringBuilder();
    foreach (var row in rows)
    {
        body.Append("<tr>");
        foreach (var cell in row.Values)
        {
            body.Append("<td>").Append(HtmlEncoder.Default.Encode(cell?.ToString() ?? string.Empty)).Append("</td>");
        }
        body.Append("</tr>\n");
    }
    return body.Length == 0
        ? "<p>Nothing was found.</p>\n"
        : $"<table>\n<tr>{Columns}</tr>\n{body}</table>\n";
}

app.MapGet("/", () => (IResult)TypedResults.Text(
    Document("<h1>Example Corp</h1>\n<ul>\n<li><a href=\"/catalog\">Catalogue</a></li>\n</ul>"), "text/html"));

app.MapGet("/catalog", (HttpContext context, string? q) =>
{
    var query = q ?? string.Empty;
    var statement = string.Format(Statement, query);
    List<Dictionary<string, object?>> rows;
    try
    {
        rows = Catalog.Search(statement);
    }
    catch (SqliteException error)
    {
        context.Items[Journal.Event] = "step1";
        return TypedResults.Text(Document(Form(query) + Failure(statement, error.Message)), "text/html", statusCode: 500);
    }
    if (JsonSerializer.Serialize(rows).Contains(Catalog.Flag))
    {
        context.Items[Journal.Event] = "flag";
    }
    return TypedResults.Text(Document(Form(query) + Results(rows)), "text/html");
});

string Failure(string statement, string error) =>
    "<h1>Search</h1>\n<p>The search failed. Debug mode is on.</p>\n"
    + $"<pre>\n{HtmlEncoder.Default.Encode(statement)}\n</pre>\n"
    + $"<pre>\n{HtmlEncoder.Default.Encode(error)}\n</pre>\n";

app.Run();
