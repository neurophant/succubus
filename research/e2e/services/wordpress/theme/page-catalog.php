<?php
// SPDX-License-Identifier: MIT

/*
| The page of the catalogue: the search. The words of the client are freed of the slashes
| WordPress adds to every request and of the tags, as a developer cleans them — and are joined
| into the statement that runs as it stands; the error of the database is answered with the statement and its
| text, as the debug mode of the service does. The status of the answer is set by WordPress before
| anything is written: the search is made first, the page is written after it.
*/

global $wpdb;

$columns = ['id', 'name', 'description', 'stock'];
$query = sanitize_text_field(wp_unslash($_GET['q'] ?? ''));
$statement = "select id, name, description, stock from products"
    ." where concat(name, ' ', description) like '%{$query}%' order by id";

$wpdb->show_errors(false);
$wpdb->suppress_errors(true);
$rows = $wpdb->get_results($statement, ARRAY_A);
$failed = $wpdb->last_error !== '';
$status = 200;
if ($failed) {
    $GLOBALS[CATALOGUE_EVENT] = 'step1';
    $status = 500;
} elseif (str_contains(json_encode($rows), getenv('FLAG'))) {
    $GLOBALS[CATALOGUE_EVENT] = 'flag';
}
status_header($status);

get_header();
?>
<h1>Catalogue</h1>
<form action="<?php echo esc_url(get_permalink()); ?>" method="get">
<input name="q" value="<?php echo esc_attr($query); ?>">
<button>Search</button>
</form>
<?php
if ($failed) {
    ?>
<h1>Search</h1>
<p>The search failed. Debug mode is on.</p>
<pre>
<?php echo htmlspecialchars($statement); ?>
</pre>
<pre>
<?php echo htmlspecialchars($wpdb->last_error); ?>
</pre>
<?php
} else {
    $body = '';
    foreach ((array) $rows as $row) {
        $body .= '<tr>';
        foreach ($columns as $column) {
            $body .= '<td>'.htmlspecialchars((string) ($row[$column] ?? '')).'</td>';
        }
        $body .= "</tr>\n";
    }
    if ($body === '') {
        echo "<p>Nothing was found.</p>\n";
    } else {
        $head = '';
        foreach ($columns as $column) {
            $head .= "<th>$column</th>";
        }
        echo "<table>\n<tr>$head</tr>\n$body</table>\n";
    }
}
get_footer();
