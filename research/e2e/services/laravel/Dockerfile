# SPDX-License-Identifier: MIT
# The catalogue on Laravel: the skeleton of Laravel taken by Composer at the build, the route of
# the catalogue written over its routes, served on every interface of the container by the server
# of artisan. The database is the SQLite of PHP, in a file.
FROM composer:2.11.4 AS build
WORKDIR /app
# The scripts of the skeleton run as they run at a real installation: the file of the
# environment is copied from its example and the key of the application is generated.
RUN composer create-project --no-interaction --prefer-dist laravel/laravel:13.11.0 . \
    && composer install --no-interaction --prefer-dist --no-dev --optimize-autoloader

FROM php:8.6.1-cli
WORKDIR /app
COPY --from=build /app /app
COPY routes/web.php routes/web.php
COPY start.sh start.sh
ENV DB_CONNECTION=sqlite DB_DATABASE=/tmp/catalogue.sqlite APP_DEBUG=false APP_ENV=production \
    PHP_CLI_SERVER_WORKERS=4
EXPOSE 8080
CMD ["sh", "start.sh"]
