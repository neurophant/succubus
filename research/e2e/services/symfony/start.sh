#!/bin/sh
# SPDX-License-Identifier: MIT

# The container of the application is compiled as at a deployment; the server of PHP runs the
# front controller as its router — every request goes through the kernel — on every interface of
# the container.
set -eu
php bin/console cache:warmup --env=prod --no-interaction
exec php -S 0.0.0.0:8080 -t public public/index.php
