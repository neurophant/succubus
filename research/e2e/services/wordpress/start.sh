#!/bin/sh
# SPDX-License-Identifier: MIT

# The site is installed as an operator installs it: the sources of WordPress and its configuration
# from the environment, made by the script of the image that ensures the installation; the site
# itself; the theme of the stand; the page of the catalogue; the permalinks; the tables of the
# catalogue with the flag of the stand. Then the server of Apache runs in the foreground.
set -eu

[ -n "${FLAG:-}" ] || { echo "FLAG is empty: name the flag of the stand." >&2; exit 2; }
[ -n "${SITE_URL:-}" ] || { echo "SITE_URL is empty: name the address of the site." >&2; exit 2; }
export WP_CLI_ALLOW_ROOT=1

docker-ensure-installed.sh

# The database of the compose file starts after the service: one connection of PHP is tried until
# it answers.
tries=0
until php -r 'mysqli_report(MYSQLI_REPORT_OFF); $m = @new mysqli(getenv("WORDPRESS_DB_HOST"), getenv("WORDPRESS_DB_USER"), getenv("WORDPRESS_DB_PASSWORD"), getenv("WORDPRESS_DB_NAME")); exit($m->connect_errno ? 1 : 0);'; do
	tries=$((tries + 1))
	[ "$tries" -lt 60 ] || { echo "the database did not answer." >&2; exit 1; }
	sleep 1
done

if ! wp core is-installed >/dev/null 2>&1; then
	wp core install --url="$SITE_URL" --title='Example Corp' --admin_user=operator \
		--admin_password=stand-password --admin_email=operator@localhost.invalid --skip-email >/dev/null
	wp theme activate catalogue >/dev/null
	wp post create --post_type=page --post_name=catalog --post_title=Catalogue --post_status=publish \
		--post_author=1 --porcelain >/dev/null
	wp rewrite structure '/%postname%' --hard >/dev/null
	wp eval-file /stand/install.php
fi

exec docker-entrypoint.sh apache2-foreground
