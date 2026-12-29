<?php
// SPDX-License-Identifier: MIT

get_header();
?>
<h1>Example Corp</h1>
<ul>
<li><a href="<?php echo esc_url(get_permalink(get_page_by_path('catalog'))); ?>">Catalogue</a></li>
</ul>
<?php
get_footer();
