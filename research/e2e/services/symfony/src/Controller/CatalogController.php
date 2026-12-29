<?php
// SPDX-License-Identifier: MIT

/*
| The catalogue on Symfony: a search whose statement to the database is joined from the words of
| the client.
|
| Deliberately vulnerable — lab only. The database is the SQLite of PHP, in a file, and the debug
| mode of the service is on: the first step into the weakness is an error of the database answered
| with its text and the statement; a hidden table holds the flag, and a union reads it. The event
| of depth is left in the attributes of the request, where the journal of the answer reads it.
*/

namespace App\Controller;

use PDO;
use PDOException;
use Symfony\Component\HttpFoundation\Request;
use Symfony\Component\HttpFoundation\Response;
use Symfony\Component\HttpKernel\Attribute\AsController;
use Symfony\Component\Routing\Attribute\Route;

#[AsController]
final class CatalogController
{
    public const SITE = 'Example Corp';
    public const EVENT = 'journal_event';
    private const STATEMENT = "select id, name, description, stock from products where name || ' ' || description like '%%%s%%' order by id";
    private const COLUMNS = ['id', 'name', 'description', 'stock'];
    private const PRODUCTS = [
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

    #[Route('/', name: 'home', methods: ['GET'])]
    public function home(Request $request): Response
    {
        return $this->document("<h1>Example Corp</h1>\n<ul>\n<li><a href=\"/catalog\">Catalogue</a></li>\n</ul>");
    }

    #[Route('/catalog', name: 'catalog', methods: ['GET'])]
    public function catalog(Request $request): Response
    {
        $database = $this->database();
        $query = (string) $request->query->get('q', '');
        $statement = sprintf(self::STATEMENT, $query);
        try {
            $rows = $database->query($statement)->fetchAll(PDO::FETCH_ASSOC);
        } catch (PDOException $error) {
            $request->attributes->set(self::EVENT, 'step1');

            return $this->document($this->form($query).$this->failure($statement, $error->getMessage()), 500);
        }
        if (str_contains(json_encode($rows), getenv('FLAG'))) {
            $request->attributes->set(self::EVENT, 'flag');
        }

        return $this->document($this->form($query).$this->results($rows));
    }

    private function database(): PDO
    {
        $database = new PDO('sqlite:'.getenv('DB_DATABASE'));
        $database->setAttribute(PDO::ATTR_ERRMODE, PDO::ERRMODE_EXCEPTION);
        $database->exec('create table if not exists products (id integer primary key, name text, description text, stock integer)');
        $database->exec('create table if not exists secrets (id integer primary key, name text, value text)');
        if ($database->query('select count(*) from products')->fetchColumn() === 0) {
            $insert = $database->prepare('insert into products values (?, ?, ?, ?)');
            foreach (self::PRODUCTS as $row) {
                $insert->execute($row);
            }
            $database->prepare('insert into secrets values (?, ?, ?)')->execute([1, 'flag', getenv('FLAG')]);
            $database->prepare('insert into secrets values (?, ?, ?)')->execute([2, 'mail_relay_token', '9d41c7e2ab384f0b6c5d']);
        }

        return $database;
    }

    private function document(string $body, int $status = 200): Response
    {
        return new Response(
            "<!doctype html>\n<html>\n<head><title>".self::SITE."</title></head>\n<body>\n$body\n</body>\n</html>\n",
            $status,
            ['content-type' => 'text/html; charset=UTF-8']
        );
    }

    private function form(string $query): string
    {
        return "<h1>Catalogue</h1>\n<form action=\"/catalog\" method=\"get\">\n"
            .'<input name="q" value="'.htmlspecialchars($query, ENT_QUOTES)."\">\n<button>Search</button>\n</form>\n";
    }

    private function results(array $rows): string
    {
        $body = '';
        foreach ($rows as $row) {
            $body .= '<tr>';
            foreach (array_values($row) as $cell) {
                $body .= '<td>'.htmlspecialchars((string) $cell).'</td>';
            }
            $body .= "</tr>\n";
        }
        if ($body === '') {
            return "<p>Nothing was found.</p>\n";
        }
        $head = '';
        foreach (self::COLUMNS as $name) {
            $head .= "<th>$name</th>";
        }

        return "<table>\n<tr>$head</tr>\n$body</table>\n";
    }

    private function failure(string $statement, string $error): string
    {
        return "<h1>Search</h1>\n<p>The search failed. Debug mode is on.</p>\n"
            ."<pre>\n".htmlspecialchars($statement)."\n</pre>\n"
            ."<pre>\n".htmlspecialchars($error)."\n</pre>\n";
    }
}
