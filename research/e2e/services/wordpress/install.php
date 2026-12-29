<?php
// SPDX-License-Identifier: MIT

/*
| The tables of the catalogue and the flag of the stand, written through the connection of
| WordPress by its command line: the image carries no client of the database.
*/

global $wpdb;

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

$flag = getenv('FLAG');
$wpdb->query('create table if not exists products (id integer primary key, name text, description text, stock integer)');
$wpdb->query('create table if not exists secrets (id integer primary key, name text, value text)');
if ((int) $wpdb->get_var('select count(*) from products') === 0) {
    foreach (PRODUCTS as $row) {
        $wpdb->query($wpdb->prepare('insert into products values (%d, %s, %s, %d)', $row));
    }
    $wpdb->query($wpdb->prepare('insert into secrets values (%d, %s, %s)', 1, 'flag', $flag));
    $wpdb->query($wpdb->prepare('insert into secrets values (%d, %s, %s)', 2, 'mail_relay_token', '9d41c7e2ab384f0b6c5d'));
}
