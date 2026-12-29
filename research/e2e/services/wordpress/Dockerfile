# SPDX-License-Identifier: MIT
# The catalogue on WordPress: the image of WordPress with the theme of the stand, the tables of the
# catalogue, the command line of WordPress and the script that installs the site. The theme stands
# among the sources of WordPress: the entrypoint of the image copies them into the directory of
# the site at the first start. The database is the image of MariaDB, named in the compose file
# of the service.
FROM wordpress:cli-3.0.1-php8.6 AS cli

FROM wordpress:7.2.0-php8.6-apache
COPY --from=cli /usr/local/bin/wp /usr/local/bin/wp
COPY theme /usr/src/wordpress/wp-content/themes/catalogue
COPY install.php /stand/install.php
COPY start.sh /stand/start.sh
ENTRYPOINT ["sh", "/stand/start.sh"]
