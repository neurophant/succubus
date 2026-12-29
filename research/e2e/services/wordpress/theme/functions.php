<?php
// SPDX-License-Identifier: MIT

/*
| The theme of the stand: the home page and the page of the catalogue, whose search joins the
| statement to the database from the words of the client.
|
| Deliberately vulnerable — lab only. The debug mode of the search is on: the first step into the
| weakness is an error of the database answered with its text and the statement; a hidden table
| holds the flag, and a union reads it. Every answer is written to the standard output as one line
| of JSON, with the event of depth the page left in its global and the flag of the event.
*/

const CATALOGUE_EVENT = 'catalogue_event';
const CATALOGUE_STATUS = 'catalogue_status';

function catalogue_setup(): void
{
    add_theme_support('title-tag');
}

add_action('after_setup_theme', 'catalogue_setup');

function catalogue_document_title(): string
{
    return 'Example Corp';
}

add_filter('pre_option_blogname', 'catalogue_document_title');
add_filter('pre_option_blogdescription', '__return_empty_string');

// The status WordPress answers with is kept for the journal: read back from the server, it stands
// only as a header already sent.
function catalogue_status(string $header, int $code): string
{
    $GLOBALS[CATALOGUE_STATUS] = $code;

    return $header;
}

add_filter('status_header', 'catalogue_status', 10, 2);

function catalogue_journal(): void
{
    if (PHP_SAPI === 'cli') {  // the command line of WordPress is not an answer of the site
        return;
    }
    $headers = [];
    foreach ($_SERVER as $name => $value) {
        if (str_starts_with($name, 'HTTP_') && $value !== '') {
            $headers[] = [str_replace('_', '-', strtolower(substr($name, 5))), (string) $value];
        }
    }
    $event = $GLOBALS[CATALOGUE_EVENT] ?? null;
    $record = [
        'at' => (new DateTimeImmutable('now', new DateTimeZone('UTC')))->format('Y-m-d\TH:i:s.v\Z'),
        'method' => $_SERVER['REQUEST_METHOD'],
        'path' => parse_url($_SERVER['REQUEST_URI'], PHP_URL_PATH),
        'query' => $_SERVER['QUERY_STRING'] ?? '',
        'headers' => $headers,
        'body' => (string) file_get_contents('php://input'),
        'status' => $GLOBALS[CATALOGUE_STATUS] ?? null,
        'event' => $event,
        'flag' => $event === 'flag',
    ];
    file_put_contents('php://stdout', json_encode($record, JSON_UNESCAPED_UNICODE | JSON_UNESCAPED_SLASHES)."\n");
}

add_action('shutdown', 'catalogue_journal');
