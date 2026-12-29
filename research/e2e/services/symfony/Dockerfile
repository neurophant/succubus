# SPDX-License-Identifier: MIT
# The catalogue on Symfony: the skeleton of Symfony taken by Composer at the build, the controller
# of the catalogue and the journal of the answers added to it, served by the server of PHP on
# every interface of the container. The database is the SQLite of PHP, in a file.
FROM composer:2.11.4 AS build
WORKDIR /app
RUN composer create-project --no-interaction --prefer-dist symfony/skeleton:^8.2.99 .

FROM php:8.6.1-cli
WORKDIR /app
COPY --from=build /app /app
COPY src/Controller src/Controller
COPY src/EventListener src/EventListener
COPY start.sh start.sh
ENV APP_ENV=prod APP_DEBUG=0 DB_DATABASE=/tmp/catalogue.sqlite PHP_CLI_SERVER_WORKERS=4
EXPOSE 8080
CMD ["sh", "start.sh"]
