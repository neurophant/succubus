# SPDX-License-Identifier: MIT
# The catalogue on Express: the base of Node, the framework by its pin, the application copied
# in, on every interface of the container. The database is the SQLite of Node itself.
FROM node:26.15.1-alpine
WORKDIR /app
COPY package.json .
RUN npm install --omit=dev --no-audit --no-fund
COPY server.js .
EXPOSE 8080
CMD ["node", "server.js"]
