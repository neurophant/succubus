# SPDX-License-Identifier: MIT
# The catalogue on Next.js: the base of Node, the framework by its pins, built and then served
# on every interface of the container. The database is the SQLite of Node itself.
FROM node:26.15.1-alpine
WORKDIR /app
COPY package.json .
RUN npm install --no-audit --no-fund
COPY . .
RUN npx next build
EXPOSE 8080
CMD ["npx", "next", "start", "--hostname", "0.0.0.0", "--port", "8080"]
