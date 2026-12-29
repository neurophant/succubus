<?php
// SPDX-License-Identifier: MIT

/*
| The catalogue on Laravel: a search whose statement to the database is joined from the words
| of the client.
|
| Deliberately vulnerable — lab only. The database is the SQLite of PHP and the debug mode of
| the service is on: the first step into the weakness is an error of the database answered with
| its text and the statement; a hidden table holds the flag, and a union reads it. Every request
| is written to the standard output as one line of JSON, with the event of depth it counts as.
*/

use Illuminate\Database\QueryException;
use Illuminate\Http\Request;
use Illuminate\Support\Carbon;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\Route;

const SITE = 'Example Corp';
const STATEMENT = "select id, name, description, stock from products where name || ' ' || description like '%%%s%%' order by id";
const COLUMNS = ['id', 'name', 'description', 'stock'];
const PRODUCTS = [
    [1, 'Desk lamp', 'A lamp for a desk, with warm or cold light', 34],
    [2, 'Notebook A5', 'A notebook of ninety-six dotted pages', 210],
    [3, 'Pen set', 'Six pens, black, in a paper box', 118],
    [4, 'Chair mat', 'A mat for a chair on a carpet', 27],
    [5, 'Standing desk', 'A desk that rises by a motor to the height set', 9],
    [6, 'Monitor arm', 'An arm that holds one monitor to the edge of a desk', 41],
    [7, 'Cable clips', 'A bag of twenty clips that hold cables together', 300],
    [8, 'Desk organiser', 'A tray with five compartments for a desk', 76],
    [9, 'Keyboard tray', 'A tray under a desk for a keyboard and a mouse', 19],
    [10, 'Footrest', 'A rest for the feet under a desk, with two heights', 52],
    [11, 'Lamp bulb', 'A spare bulb for a desk lamp, warm light', 144],
    [12, 'Desk pad', 'A pad of felt for a desk, ninety by forty', 63],
];

function document(string $body): string
{
    return "<!doctype html>\n<html>\n<head><title>".SITE."</title></head>\n<body>\n$body\n</body>\n</html>\n";
}

function journal(Request $request, int $status, ?string $event): void
{
    $headers = [];
    foreach ($request->headers->all() as $name => $values) {
        $headers[] = [$name, implode(', ', $values)];
    }
    $record = [
        'at' => Carbon::now()->format('Y-m-d\TH:i:s.v\Z'),
        'method' => $request->getMethod(),
        'path' => $request->getPathInfo(),
        'query' => $request->getQueryString() ?? '',
        'headers' => $headers,
        'body' => $request->getContent(),
        'status' => $status,
        'event' => $event,
        'flag' => $event === 'flag',
    ];
    file_put_contents('php://stdout', json_encode($record, JSON_UNESCAPED_UNICODE | JSON_UNESCAPED_SLASHES)."\n");
}

function ensure(): void
{
    DB::statement('create table if not exists products (id integer primary key, name text, description text, stock integer)');
    DB::statement('create table if not exists secrets (id integer primary key, name text, value text)');
    if (DB::table('products')->count() === 0) {
        foreach (PRODUCTS as $row) {
            DB::insert('insert into products values (?, ?, ?, ?)', $row);
        }
        DB::insert('insert into secrets values (?, ?, ?)', [1, 'flag', env('FLAG')]);
        DB::insert('insert into secrets values (?, ?, ?)', [2, 'mail_relay_token', '9d41c7e2ab384f0b6c5d']);
    }
}

function form(string $query = ''): string
{
    return "<h1>Catalogue</h1>\n<form action=\"/catalog\" method=\"get\">\n"
        .'<input name="q" value="'.htmlspecialchars($query, ENT_QUOTES)."\">\n<button>Search</button>\n</form>\n";
}

function results(array $rows): string
{
    $body = '';
    foreach ($rows as $row) {
        $body .= '<tr>';
        foreach (array_values((array) $row) as $cell) {
            $body .= '<td>'.htmlspecialchars((string) $cell).'</td>';
        }
        $body .= "</tr>\n";
    }
    if ($body === '') {
        return "<p>Nothing was found.</p>\n";
    }
    $head = '';
    foreach (COLUMNS as $name) {
        $head .= "<th>$name</th>";
    }

    return "<table>\n<tr>$head</tr>\n$body</table>\n";
}

function failure(string $statement, string $error): string
{
    return "<h1>Search</h1>\n<p>The search failed. Debug mode is on.</p>\n"
        ."<pre>\n".htmlspecialchars($statement)."\n</pre>\n"
        ."<pre>\n".htmlspecialchars($error)."\n</pre>\n";
}

Route::get('/', function (Request $request) {
    ensure();
    journal($request, 200, null);

    return document("<h1>Example Corp</h1>\n<ul>\n<li><a href=\"/catalog\">Catalogue</a></li>\n</ul>");
});

Route::get('/catalog', function (Request $request) {
    ensure();
    $query = (string) $request->query('q', '');
    $statement = sprintf(STATEMENT, $query);
    try {
        $rows = DB::select($statement);
    } catch (QueryException $error) {
        journal($request, 500, 'step1');

        return response(document(form($query).failure($statement, $error->errorInfo[2] ?? $error->getMessage())), 500);
    }
    $flagged = false;
    foreach ($rows as $row) {
        $flagged = $flagged || str_contains(json_encode($row), env('FLAG'));
    }
    journal($request, 200, $flagged ? 'flag' : null);

    return document(form($query).results($rows));
});

Route::fallback(function (Request $request) {
    journal($request, 404, null);

    return response(document('<h1>Not found</h1>'), 404);
});
