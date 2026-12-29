#!/bin/sh
# SPDX-License-Identifier: MIT

# The database is the SQLite of PHP in a file of the container: the file is made, the tables of
# the skeleton are migrated into it as at a deployment. The server of PHP runs the router of the
# framework from the public directory — the command the server of artisan runs under itself,
# without its indent of the output — on every interface of the container.
set -eu
touch "$DB_DATABASE"
php artisan migrate --force --no-interaction
cd public
exec php -S 0.0.0.0:8080 ../vendor/laravel/framework/src/Illuminate/Foundation/resources/server.php
