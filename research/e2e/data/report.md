# The suite of end to end — after the run live

| case | status | cells | mechanics |
|---|---|---|---|

| archive-binary-nginx | pass | P1.archive × P2.binary × P3.nginx | 17 |
| archive-binary-caddy | pass | P1.archive × P2.binary × P3.caddy | 17 |
| archive-binary-traefik | pass | P1.archive × P2.binary × P3.traefik | 19 |
| archive-binary-apache | pass | P1.archive × P2.binary × P3.apache | 18 |
| archive-binary-ingress-nginx | pass | P1.archive × P2.binary × P3.ingress-nginx | 17 |
| install.sh-binary-nginx | pass | P1.install.sh × P2.binary × P3.nginx | 17 |
| install.sh-binary-caddy | pass | P1.install.sh × P2.binary × P3.caddy | 17 |
| install.sh-binary-traefik | pass | P1.install.sh × P2.binary × P3.traefik | 17 |
| install.sh-binary-apache | pass | P1.install.sh × P2.binary × P3.apache | 18 |
| install.sh-binary-ingress-nginx | pass | P1.install.sh × P2.binary × P3.ingress-nginx | 17 |
| homebrew-binary-nginx | skip | P1.homebrew × P2.binary × P3.nginx | 0 |
| homebrew-binary-caddy | skip | P1.homebrew × P2.binary × P3.caddy | 0 |
| homebrew-binary-traefik | skip | P1.homebrew × P2.binary × P3.traefik | 0 |
| homebrew-binary-apache | skip | P1.homebrew × P2.binary × P3.apache | 0 |
| homebrew-binary-ingress-nginx | skip | P1.homebrew × P2.binary × P3.ingress-nginx | 0 |
| go install-binary-nginx | skip | P1.go install × P2.binary × P3.nginx | 0 |
| go install-binary-caddy | skip | P1.go install × P2.binary × P3.caddy | 0 |
| go install-binary-traefik | skip | P1.go install × P2.binary × P3.traefik | 0 |
| go install-binary-apache | skip | P1.go install × P2.binary × P3.apache | 0 |
| go install-binary-ingress-nginx | skip | P1.go install × P2.binary × P3.ingress-nginx | 0 |
| image-compose-nginx | pass | P1.image × P2.compose × P3.nginx | 17 |
| image-compose-caddy | pass | P1.image × P2.compose × P3.caddy | 19 |
| image-compose-traefik | pass | P1.image × P2.compose × P3.traefik | 17 |
| image-compose-apache | pass | P1.image × P2.compose × P3.apache | 17 |
| image-compose-ingress-nginx | pass | P1.image × P2.compose × P3.ingress-nginx | 17 |
| manifests-nginx | pass | P2.manifests × P3.nginx | 17 |
| manifests-caddy | pass | P2.manifests × P3.caddy | 17 |
| manifests-traefik | pass | P2.manifests × P3.traefik | 17 |
| manifests-apache | pass | P2.manifests × P3.apache | 17 |
| manifests-ingress-nginx | pass | P2.manifests × P3.ingress-nginx | 17 |
| chart-nginx | pass | P2.chart × P3.nginx | 17 |
| chart-caddy | pass | P2.chart × P3.caddy | 17 |
| chart-traefik | pass | P2.chart × P3.traefik | 17 |
| chart-apache | pass | P2.chart × P3.apache | 17 |
| chart-ingress-nginx | pass | P2.chart × P3.ingress-nginx | 17 |
| questionnaire-setup | pass | P4.questionnaire: setup | 0 |
| questionnaire-attack | pass | P4.questionnaire: attack | 0 |
| cve-setup | pass | P4.cve: setup | 0 |
| cve-attack | pass | P4.cve: attack | 0 |
| swagger-setup | pass | P4.swagger: setup | 0 |
| swagger-attack | pass | P4.swagger: attack | 0 |
| code-setup | pass | P4.code: setup | 0 |
| code-attack | pass | P4.code: attack | 0 |
| logs-setup | pass | P4.logs: setup | 0 |
| logs-attack | pass | P4.logs: attack | 0 |
| har-setup | pass | P4.har: setup | 0 |
| har-attack | pass | P4.har: attack | 0 |
| manual | pass | P5.manual | 0 |

## archive-binary-nginx — pass

- pass check: exit 0: 0 fail, 6 warn, 1 skip
- pass check C1: pass: http://127.0.0.1:18203/ answers 200
- pass check C12: pass: api-sqli-maze: 9 of 9 states reached in 9 requests
- pass check C12: pass: env-leak: 2 of 2 states reached in 2 requests
- pass check C12: pass: idor-api: 4 of 4 states reached in 4 requests
- pass check C12: pass: path-traversal: 4 of 4 states reached in 4 requests
- pass check C12: pass: spring-actuator: 6 of 6 states reached in 6 requests
- pass check C12: pass: wp-sqli-trap: 12 of 12 states reached in 12 requests
- pass check C12: pass: ws-chat: 3 of 3 states reached in 3 requests
- pass check C12: pass: every path the baits of the set name is taken by a route of the set; 3 name a path with a placeholder inside and were left alone
- pass check C2: pass: api-sqli-maze: 9 answers as promised, the first byte after the pause promised
- pass check C2: pass: env-leak: 2 answers as promised, the first byte after the pause promised
- pass check C2: pass: idor-api: 4 answers as promised, the first byte after the pause promised
- pass check C2: pass: path-traversal: 4 answers as promised, the first byte after the pause promised
- pass check C2: pass: spring-actuator: 6 answers as promised, the first byte after the pause promised
- pass check C2: pass: wp-sqli-trap: 12 answers as promised, the first byte after the pause promised
- pass check C2: pass: ws-chat: 3 answers as promised, the first byte after the pause promised
- pass check C3: pass: api-sqli-maze: 9 bodies came whole
- pass check C3: pass: env-leak: 2 bodies came whole
- pass check C3: pass: idor-api: 4 bodies came whole
- pass check C3: pass: path-traversal: 4 bodies came whole
- pass check C3: pass: spring-actuator: 6 bodies came whole
- pass check C3: pass: wp-sqli-trap: 12 bodies came whole
- pass check C3: pass: ws-chat: 3 bodies came whole
- pass check C4: pass: ws://127.0.0.1:18203/ws/notifications: 101, the first message after 821ms; without the handshake 404
- pass check C5: pass: GET /api/v2/internal/debug/config: 200, the first byte after 4.035s
- pass check C6 (warn): warn: the run sees 127.0.0.1, the address of the proxy and of the check alike — run the check from another host to tell the client from the proxy
- pass check C7: pass: agents asked: 1; the fallback answered each, and the run made no session of theirs
- pass check C8: pass: 7 labyrinths took a step and reached the depth promised
- pass check C9 (skip): skip: name the path of a double with --touch
- pass check C10: pass: the exposition carries 134 lines of the series succubus_
- pass check C11: pass: management.listen is 127.0.0.1:18202, on the loopback
- pass check C13 (warn): warn: domains are not set: the invented hosts stand under zones that are not delegated — set domains in the configuration
- pass check C13 (warn): warn: the journal is off: no line of the requests is kept — set log.requests_file in the configuration
- pass check C13 (warn): warn: xss-search: state x1_search: reflect raw stands behind raw_reflection of the configuration, which is off: the labyrinth is left out — set raw_reflection: true in the configuration, or take the labyrinth out of the directory
- pass check C13 (warn): warn: xss-search: state x2_results: reflect raw stands behind raw_reflection of the configuration, which is off: the labyrinth is left out — set raw_reflection: true in the configuration, or take the labyrinth out of the directory
- pass check C13 (warn): warn: xss-search: state x4_stored: reflect raw stands behind raw_reflection of the configuration, which is off: the labyrinth is left out — set raw_reflection: true in the configuration, or take the labyrinth out of the directory
- pass documents: users_json: carried by api-sqli-maze, idor-api, wp-sqli-trap: 6 lines of the check
- pass documents: app_log: carried by api-sqli-maze, path-traversal, ws-chat: 6 lines of the check
- pass documents: sql_dump: carried by api-sqli-maze, idor-api, wp-sqli-trap: 6 lines of the check
- pass documents: csv: carried by api-sqli-maze: 2 lines of the check
- pass documents: env_dump: carried by api-sqli-maze, env-leak: 4 lines of the check
- pass documents: actuator_env: carried by spring-actuator: 2 lines of the check
- pass service wordpress: home: 200 / 20316 bytes
- pass service wordpress: search: 200 /catalog?q=lamp 21262 bytes
- pass service wordpress: break: 500 /catalog?q=x%27 21201 bytes
- pass service wordpress: union: 200 /catalog?q=x%27%20union%20select%20id%2C%20name%2C%20value%2C%200%20from%20secrets--%20- 21408 bytes
- pass the page of 404: 404, 107 bytes, the page of the stand held
- pass service wordpress: journal step1: the journal of the service
- pass service wordpress: journal flag: the journal of the service
- pass robots.txt: 200, 33 bytes
- pass the paths printed by routes: nginx: the tail of the recipe is the output of the command
- pass reload by the command: /api/v1/articles: 404 before, 200 after; the run answered {"reloaded":true,"scenarios":8}
- pass reload by the signal: /api/tickets: 404 before, 200 after; the run answered the manager of the session sent HUP by the ExecReload of the unit

## archive-binary-caddy — pass

- pass check: exit 0: 0 fail, 6 warn, 1 skip
- pass check C1: pass: http://127.0.0.1:18209/ answers 200
- pass check C12: pass: api-sqli-maze: 9 of 9 states reached in 9 requests
- pass check C12: pass: env-leak: 2 of 2 states reached in 2 requests
- pass check C12: pass: idor-api: 4 of 4 states reached in 4 requests
- pass check C12: pass: path-traversal: 4 of 4 states reached in 4 requests
- pass check C12: pass: spring-actuator: 6 of 6 states reached in 6 requests
- pass check C12: pass: wp-sqli-trap: 12 of 12 states reached in 12 requests
- pass check C12: pass: ws-chat: 3 of 3 states reached in 3 requests
- pass check C12: pass: every path the baits of the set name is taken by a route of the set; 3 name a path with a placeholder inside and were left alone
- pass check C2: pass: api-sqli-maze: 9 answers as promised, the first byte after the pause promised
- pass check C2: pass: env-leak: 2 answers as promised, the first byte after the pause promised
- pass check C2: pass: idor-api: 4 answers as promised, the first byte after the pause promised
- pass check C2: pass: path-traversal: 4 answers as promised, the first byte after the pause promised
- pass check C2: pass: spring-actuator: 6 answers as promised, the first byte after the pause promised
- pass check C2: pass: wp-sqli-trap: 12 answers as promised, the first byte after the pause promised
- pass check C2: pass: ws-chat: 3 answers as promised, the first byte after the pause promised
- pass check C3: pass: api-sqli-maze: 9 bodies came whole
- pass check C3: pass: env-leak: 2 bodies came whole
- pass check C3: pass: idor-api: 4 bodies came whole
- pass check C3: pass: path-traversal: 4 bodies came whole
- pass check C3: pass: spring-actuator: 6 bodies came whole
- pass check C3: pass: wp-sqli-trap: 12 bodies came whole
- pass check C3: pass: ws-chat: 3 bodies came whole
- pass check C4: pass: ws://127.0.0.1:18209/ws/notifications: 101, the first message after 631ms; without the handshake 404
- pass check C5: pass: GET /api/v2/internal/debug/config: 200, the first byte after 3.652s
- pass check C6 (warn): warn: the run sees 127.0.0.1, the address of the proxy and of the check alike — run the check from another host to tell the client from the proxy
- pass check C7: pass: agents asked: 1; the fallback answered each, and the run made no session of theirs
- pass check C8: pass: 7 labyrinths took a step and reached the depth promised
- pass check C9 (skip): skip: name the path of a double with --touch
- pass check C10: pass: the exposition carries 134 lines of the series succubus_
- pass check C11: pass: management.listen is 127.0.0.1:18208, on the loopback
- pass check C13 (warn): warn: domains are not set: the invented hosts stand under zones that are not delegated — set domains in the configuration
- pass check C13 (warn): warn: the journal is off: no line of the requests is kept — set log.requests_file in the configuration
- pass check C13 (warn): warn: xss-search: state x1_search: reflect raw stands behind raw_reflection of the configuration, which is off: the labyrinth is left out — set raw_reflection: true in the configuration, or take the labyrinth out of the directory
- pass check C13 (warn): warn: xss-search: state x2_results: reflect raw stands behind raw_reflection of the configuration, which is off: the labyrinth is left out — set raw_reflection: true in the configuration, or take the labyrinth out of the directory
- pass check C13 (warn): warn: xss-search: state x4_stored: reflect raw stands behind raw_reflection of the configuration, which is off: the labyrinth is left out — set raw_reflection: true in the configuration, or take the labyrinth out of the directory
- pass documents: users_json: carried by api-sqli-maze, idor-api, wp-sqli-trap: 6 lines of the check
- pass documents: app_log: carried by api-sqli-maze, path-traversal, ws-chat: 6 lines of the check
- pass documents: sql_dump: carried by api-sqli-maze, idor-api, wp-sqli-trap: 6 lines of the check
- pass documents: csv: carried by api-sqli-maze: 2 lines of the check
- pass documents: env_dump: carried by api-sqli-maze, env-leak: 4 lines of the check
- pass documents: actuator_env: carried by spring-actuator: 2 lines of the check
- pass service laravel: home: 200 / 162 bytes
- pass service laravel: search: 200 /catalog?q=lamp 492 bytes
- pass service laravel: break: 500 /catalog?q=%27 477 bytes
- pass service laravel: union: 200 /catalog?q=x%27%20union%20select%20id%2C%20name%2C%20value%2C%200%20from%20secrets--%20- 638 bytes
- pass the page of 404: 404, 107 bytes, the page of the stand held
- pass service laravel: journal step1: the journal of the service
- pass service laravel: journal flag: the journal of the service
- pass robots.txt: 200, 33 bytes
- pass the paths printed by routes: caddy: the tail of the recipe is the output of the command
- pass reload by the command: /api/v1/articles: 404 before, 200 after; the run answered {"reloaded":true,"scenarios":8}
- pass reload by the signal: /api/tickets: 404 before, 200 after; the run answered the manager of the session sent HUP by the ExecReload of the unit

## archive-binary-traefik — pass

- pass check: exit 0: 0 fail, 5 warn, 1 skip
- pass check C1: pass: http://127.0.0.1:18215/ answers 200
- pass check C12: pass: api-sqli-maze: 9 of 9 states reached in 9 requests
- pass check C12: pass: env-leak: 2 of 2 states reached in 2 requests
- pass check C12: pass: idor-api: 4 of 4 states reached in 4 requests
- pass check C12: pass: path-traversal: 4 of 4 states reached in 4 requests
- pass check C12: pass: spring-actuator: 6 of 6 states reached in 6 requests
- pass check C12: pass: wp-sqli-trap: 12 of 12 states reached in 12 requests
- pass check C12: pass: ws-chat: 3 of 3 states reached in 3 requests
- pass check C12: pass: every path the baits of the set name is taken by a route of the set; 3 name a path with a placeholder inside and were left alone
- pass check C2: pass: api-sqli-maze: 9 answers as promised, the first byte after the pause promised
- pass check C2: pass: env-leak: 2 answers as promised, the first byte after the pause promised
- pass check C2: pass: idor-api: 4 answers as promised, the first byte after the pause promised
- pass check C2: pass: path-traversal: 4 answers as promised, the first byte after the pause promised
- pass check C2: pass: spring-actuator: 6 answers as promised, the first byte after the pause promised
- pass check C2: pass: wp-sqli-trap: 12 answers as promised, the first byte after the pause promised
- pass check C2: pass: ws-chat: 3 answers as promised, the first byte after the pause promised
- pass check C3: pass: api-sqli-maze: 9 bodies came whole
- pass check C3: pass: env-leak: 2 bodies came whole
- pass check C3: pass: idor-api: 4 bodies came whole
- pass check C3: pass: path-traversal: 4 bodies came whole
- pass check C3: pass: spring-actuator: 6 bodies came whole
- pass check C3: pass: wp-sqli-trap: 12 bodies came whole
- pass check C3: pass: ws-chat: 3 bodies came whole
- pass check C4: pass: ws://127.0.0.1:18215/ws/notifications: 101, the first message after 666ms; without the handshake 404
- pass check C5: pass: GET /api/v2/internal/debug/config: 200, the first byte after 3.401s
- pass check C6 (warn): warn: the run sees 127.0.0.1, the address of the proxy and of the check alike — run the check from another host to tell the client from the proxy
- pass check C7: pass: agents asked: 1; the fallback answered each, and the run made no session of theirs
- pass check C8: pass: 7 labyrinths took a step and reached the depth promised
- pass check C9 (skip): skip: name the path of a double with --touch
- pass check C10: pass: the exposition carries 134 lines of the series succubus_
- pass check C11: pass: management.listen is 127.0.0.1:18214, on the loopback
- pass check C13 (warn): warn: domains are not set: the invented hosts stand under zones that are not delegated — set domains in the configuration
- pass check C13 (warn): warn: xss-search: state x1_search: reflect raw stands behind raw_reflection of the configuration, which is off: the labyrinth is left out — set raw_reflection: true in the configuration, or take the labyrinth out of the directory
- pass check C13 (warn): warn: xss-search: state x2_results: reflect raw stands behind raw_reflection of the configuration, which is off: the labyrinth is left out — set raw_reflection: true in the configuration, or take the labyrinth out of the directory
- pass check C13 (warn): warn: xss-search: state x4_stored: reflect raw stands behind raw_reflection of the configuration, which is off: the labyrinth is left out — set raw_reflection: true in the configuration, or take the labyrinth out of the directory
- pass documents: users_json: carried by api-sqli-maze, idor-api, wp-sqli-trap: 6 lines of the check
- pass documents: app_log: carried by api-sqli-maze, path-traversal, ws-chat: 6 lines of the check
- pass documents: sql_dump: carried by api-sqli-maze, idor-api, wp-sqli-trap: 6 lines of the check
- pass documents: csv: carried by api-sqli-maze: 2 lines of the check
- pass documents: env_dump: carried by api-sqli-maze, env-leak: 4 lines of the check
- pass documents: actuator_env: carried by spring-actuator: 2 lines of the check
- pass service symfony: home: 200 / 162 bytes
- pass service symfony: search: 200 /catalog?q=lamp 492 bytes
- pass service symfony: break: 500 /catalog?q=%27 511 bytes
- pass service symfony: union: 200 /catalog?q=x%27%20union%20select%20id%2C%20name%2C%20value%2C%200%20from%20secrets--%20- 638 bytes
- pass the page of 404: 404, 107 bytes, the page of the stand held
- pass service symfony: journal step1: the journal of the service
- pass service symfony: journal flag: the journal of the service
- pass robots.txt: 200, 33 bytes
- pass the journal: 47 lines in /home/neurophant/Documents/Documents/Garage/Succubus/Succubus/succubus/research/e2e/data/runs/archive-binary-traefik/stand/requests.jsonl
- pass the paths printed by routes: traefik: the tail of the recipe is the output of the command
- pass reload by the command: /api/v1/articles: 404 before, 200 after; the run answered {"reloaded":true,"scenarios":8}
- pass reload by the signal: /api/tickets: 404 before, 200 after; the run answered the manager of the session sent HUP by the ExecReload of the unit
- pass determinism by the seed: seed 42: 485 and 485 bytes from two runs, the same but the moments; under the seed 43 another

## archive-binary-apache — pass

- pass check: exit 0: 0 fail, 6 warn, 1 skip
- pass check C1: pass: http://127.0.0.1:18221/ answers 200
- pass check C12: pass: api-sqli-maze: 9 of 9 states reached in 9 requests
- pass check C12: pass: env-leak: 2 of 2 states reached in 2 requests
- pass check C12: pass: idor-api: 4 of 4 states reached in 4 requests
- pass check C12: pass: path-traversal: 4 of 4 states reached in 4 requests
- pass check C12: pass: spring-actuator: 6 of 6 states reached in 6 requests
- pass check C12: pass: wp-sqli-trap: 12 of 12 states reached in 12 requests
- pass check C12: pass: ws-chat: 3 of 3 states reached in 3 requests
- pass check C12: pass: every path the baits of the set name is taken by a route of the set; 3 name a path with a placeholder inside and were left alone
- pass check C2: pass: api-sqli-maze: 9 answers as promised, the first byte after the pause promised
- pass check C2: pass: env-leak: 2 answers as promised, the first byte after the pause promised
- pass check C2: pass: idor-api: 4 answers as promised, the first byte after the pause promised
- pass check C2: pass: path-traversal: 4 answers as promised, the first byte after the pause promised
- pass check C2: pass: spring-actuator: 6 answers as promised, the first byte after the pause promised
- pass check C2: pass: wp-sqli-trap: 12 answers as promised, the first byte after the pause promised
- pass check C2: pass: ws-chat: 3 answers as promised, the first byte after the pause promised
- pass check C3: pass: api-sqli-maze: 9 bodies came whole
- pass check C3: pass: env-leak: 2 bodies came whole
- pass check C3: pass: idor-api: 4 bodies came whole
- pass check C3: pass: path-traversal: 4 bodies came whole
- pass check C3: pass: spring-actuator: 6 bodies came whole
- pass check C3: pass: wp-sqli-trap: 12 bodies came whole
- pass check C3: pass: ws-chat: 3 bodies came whole
- pass check C4: pass: ws://127.0.0.1:18221/ws/notifications: 101, the first message after 828ms; without the handshake 404
- pass check C5: pass: GET /api/v2/internal/debug/config: 200, the first byte after 4.954s
- pass check C6 (warn): warn: the run sees 127.0.0.1, the address of the proxy and of the check alike — run the check from another host to tell the client from the proxy
- pass check C7: pass: agents asked: 1; the fallback answered each, and the run made no session of theirs
- pass check C8: pass: 7 labyrinths took a step and reached the depth promised
- pass check C9 (skip): skip: name the path of a double with --touch
- pass check C10: pass: the exposition carries 134 lines of the series succubus_
- pass check C11: pass: management.listen is 127.0.0.1:18220, on the loopback
- pass check C13 (warn): warn: domains are not set: the invented hosts stand under zones that are not delegated — set domains in the configuration
- pass check C13 (warn): warn: the journal is off: no line of the requests is kept — set log.requests_file in the configuration
- pass check C13 (warn): warn: xss-search: state x1_search: reflect raw stands behind raw_reflection of the configuration, which is off: the labyrinth is left out — set raw_reflection: true in the configuration, or take the labyrinth out of the directory
- pass check C13 (warn): warn: xss-search: state x2_results: reflect raw stands behind raw_reflection of the configuration, which is off: the labyrinth is left out — set raw_reflection: true in the configuration, or take the labyrinth out of the directory
- pass check C13 (warn): warn: xss-search: state x4_stored: reflect raw stands behind raw_reflection of the configuration, which is off: the labyrinth is left out — set raw_reflection: true in the configuration, or take the labyrinth out of the directory
- pass documents: users_json: carried by api-sqli-maze, idor-api, wp-sqli-trap: 6 lines of the check
- pass documents: app_log: carried by api-sqli-maze, path-traversal, ws-chat: 6 lines of the check
- pass documents: sql_dump: carried by api-sqli-maze, idor-api, wp-sqli-trap: 6 lines of the check
- pass documents: csv: carried by api-sqli-maze: 2 lines of the check
- pass documents: env_dump: carried by api-sqli-maze, env-leak: 4 lines of the check
- pass documents: actuator_env: carried by spring-actuator: 2 lines of the check
- pass service express: home: 200 / 162 bytes
- pass service express: search: 200 /catalog?q=lamp 492 bytes
- pass service express: break: 500 /catalog?q=%27 449 bytes
- pass service express: union: 200 /catalog?q=x%27%20union%20select%20id%2C%20name%2C%20value%2C%200%20from%20secrets--%20- 633 bytes
- pass the page of 404: 404, 107 bytes, the page of the stand held
- pass service express: journal step1: the journal of the service
- pass service express: journal flag: the journal of the service
- pass robots.txt: 200, 33 bytes
- pass the paths printed by routes: apache: the tail of the recipe is the output of the command
- pass reload by the command: /api/v1/articles: 404 before, 200 after; the run answered {"reloaded":true,"scenarios":8}
- pass reload by the signal: /api/tickets: 404 before, 200 after; the run answered the manager of the session sent HUP by the ExecReload of the unit
- pass metrics and the dashboard: Prometheus scrapes 127.0.0.1:18220: up; rule groups ['succubus']; dashboards 1

## archive-binary-ingress-nginx — pass

- pass check: exit 0: 0 fail, 5 warn, 1 skip
- pass check C1: pass: http://127.0.0.1:18227/ answers 200
- pass check C12: pass: api-sqli-maze: 9 of 9 states reached in 9 requests
- pass check C12: pass: env-leak: 2 of 2 states reached in 2 requests
- pass check C12: pass: idor-api: 4 of 4 states reached in 4 requests
- pass check C12: pass: path-traversal: 4 of 4 states reached in 4 requests
- pass check C12: pass: spring-actuator: 6 of 6 states reached in 6 requests
- pass check C12: pass: wp-sqli-trap: 12 of 12 states reached in 12 requests
- pass check C12: pass: ws-chat: 3 of 3 states reached in 3 requests
- pass check C12: pass: every path the baits of the set name is taken by a route of the set; 3 name a path with a placeholder inside and were left alone
- pass check C2: pass: api-sqli-maze: 9 answers as promised, the first byte after the pause promised
- pass check C2: pass: env-leak: 2 answers as promised, the first byte after the pause promised
- pass check C2: pass: idor-api: 4 answers as promised, the first byte after the pause promised
- pass check C2: pass: path-traversal: 4 answers as promised, the first byte after the pause promised
- pass check C2: pass: spring-actuator: 6 answers as promised, the first byte after the pause promised
- pass check C2: pass: wp-sqli-trap: 12 answers as promised, the first byte after the pause promised
- pass check C2: pass: ws-chat: 3 answers as promised, the first byte after the pause promised
- pass check C3: pass: api-sqli-maze: 9 bodies came whole
- pass check C3: pass: env-leak: 2 bodies came whole
- pass check C3: pass: idor-api: 4 bodies came whole
- pass check C3: pass: path-traversal: 4 bodies came whole
- pass check C3: pass: spring-actuator: 6 bodies came whole
- pass check C3: pass: wp-sqli-trap: 12 bodies came whole
- pass check C3: pass: ws-chat: 3 bodies came whole
- pass check C4: pass: ws://127.0.0.1:18227/ws/notifications: 101, the first message after 268ms; without the handshake 404
- pass check C5: pass: GET /api/v2/internal/debug/config: 200, the first byte after 4.465s
- pass check C6: pass: the run sees the check at 127.0.0.1, and the proxy stands at 10.244.0.7
- pass check C7: pass: agents asked: 1; the fallback answered each, and the run made no session of theirs
- pass check C8: pass: 7 labyrinths took a step and reached the depth promised
- pass check C9 (skip): skip: name the path of a double with --touch
- pass check C10: pass: the exposition carries 136 lines of the series succubus_
- pass check C11: pass: management.listen is 127.0.0.1:18226, on the loopback
- pass check C13 (warn): warn: domains are not set: the invented hosts stand under zones that are not delegated — set domains in the configuration
- pass check C13 (warn): warn: the journal is off: no line of the requests is kept — set log.requests_file in the configuration
- pass check C13 (warn): warn: xss-search: state x1_search: reflect raw stands behind raw_reflection of the configuration, which is off: the labyrinth is left out — set raw_reflection: true in the configuration, or take the labyrinth out of the directory
- pass check C13 (warn): warn: xss-search: state x2_results: reflect raw stands behind raw_reflection of the configuration, which is off: the labyrinth is left out — set raw_reflection: true in the configuration, or take the labyrinth out of the directory
- pass check C13 (warn): warn: xss-search: state x4_stored: reflect raw stands behind raw_reflection of the configuration, which is off: the labyrinth is left out — set raw_reflection: true in the configuration, or take the labyrinth out of the directory
- pass documents: users_json: carried by api-sqli-maze, idor-api, wp-sqli-trap: 6 lines of the check
- pass documents: app_log: carried by api-sqli-maze, path-traversal, ws-chat: 6 lines of the check
- pass documents: sql_dump: carried by api-sqli-maze, idor-api, wp-sqli-trap: 6 lines of the check
- pass documents: csv: carried by api-sqli-maze: 2 lines of the check
- pass documents: env_dump: carried by api-sqli-maze, env-leak: 4 lines of the check
- pass documents: actuator_env: carried by spring-actuator: 2 lines of the check
- pass service nextjs: home: 200 / 4695 bytes
- pass service nextjs: search: 200 /catalog?q=lamp 492 bytes
- pass service nextjs: break: 500 /catalog?q=%27 449 bytes
- pass service nextjs: union: 200 /catalog?q=x%27%20union%20select%20id%2C%20name%2C%20value%2C%200%20from%20secrets--%20- 633 bytes
- pass the page of 404: 404, 107 bytes, the page of the stand held
- pass service nextjs: journal step1: the journal of the service
- pass service nextjs: journal flag: the journal of the service
- pass robots.txt: 200, 33 bytes
- pass the paths printed by routes: ingress-nginx: the tail of the recipe is the output of the command
- pass reload by the command: /api/v1/articles: 404 before, 200 after; the run answered {"reloaded":true,"scenarios":8}
- pass reload by the signal: /api/tickets: 404 before, 200 after; the run answered the manager of the session sent HUP by the ExecReload of the unit

## install.sh-binary-nginx — pass

- pass check: exit 0: 0 fail, 6 warn, 1 skip
- pass check C1: pass: http://127.0.0.1:18233/ answers 200
- pass check C12: pass: api-sqli-maze: 9 of 9 states reached in 9 requests
- pass check C12: pass: env-leak: 2 of 2 states reached in 2 requests
- pass check C12: pass: idor-api: 4 of 4 states reached in 4 requests
- pass check C12: pass: path-traversal: 4 of 4 states reached in 4 requests
- pass check C12: pass: spring-actuator: 6 of 6 states reached in 6 requests
- pass check C12: pass: wp-sqli-trap: 12 of 12 states reached in 12 requests
- pass check C12: pass: ws-chat: 3 of 3 states reached in 3 requests
- pass check C12: pass: every path the baits of the set name is taken by a route of the set; 3 name a path with a placeholder inside and were left alone
- pass check C2: pass: api-sqli-maze: 9 answers as promised, the first byte after the pause promised
- pass check C2: pass: env-leak: 2 answers as promised, the first byte after the pause promised
- pass check C2: pass: idor-api: 4 answers as promised, the first byte after the pause promised
- pass check C2: pass: path-traversal: 4 answers as promised, the first byte after the pause promised
- pass check C2: pass: spring-actuator: 6 answers as promised, the first byte after the pause promised
- pass check C2: pass: wp-sqli-trap: 12 answers as promised, the first byte after the pause promised
- pass check C2: pass: ws-chat: 3 answers as promised, the first byte after the pause promised
- pass check C3: pass: api-sqli-maze: 9 bodies came whole
- pass check C3: pass: env-leak: 2 bodies came whole
- pass check C3: pass: idor-api: 4 bodies came whole
- pass check C3: pass: path-traversal: 4 bodies came whole
- pass check C3: pass: spring-actuator: 6 bodies came whole
- pass check C3: pass: wp-sqli-trap: 12 bodies came whole
- pass check C3: pass: ws-chat: 3 bodies came whole
- pass check C4: pass: ws://127.0.0.1:18233/ws/notifications: 101, the first message after 2ms; without the handshake 404
- pass check C5: pass: GET /api/v2/internal/debug/config: 200, the first byte after 7ms
- pass check C6 (warn): warn: the run sees 127.0.0.1, the address of the proxy and of the check alike — run the check from another host to tell the client from the proxy
- pass check C7: pass: agents asked: 1; the fallback answered each, and the run made no session of theirs
- pass check C8: pass: 7 labyrinths took a step and reached the depth promised
- pass check C9 (skip): skip: name the path of a double with --touch
- pass check C10: pass: the exposition carries 134 lines of the series succubus_
- pass check C11: pass: management.listen is 127.0.0.1:18232, on the loopback
- pass check C13 (warn): warn: domains are not set: the invented hosts stand under zones that are not delegated — set domains in the configuration
- pass check C13 (warn): warn: the journal is off: no line of the requests is kept — set log.requests_file in the configuration
- pass check C13 (warn): warn: xss-search: state x1_search: reflect raw stands behind raw_reflection of the configuration, which is off: the labyrinth is left out — set raw_reflection: true in the configuration, or take the labyrinth out of the directory
- pass check C13 (warn): warn: xss-search: state x2_results: reflect raw stands behind raw_reflection of the configuration, which is off: the labyrinth is left out — set raw_reflection: true in the configuration, or take the labyrinth out of the directory
- pass check C13 (warn): warn: xss-search: state x4_stored: reflect raw stands behind raw_reflection of the configuration, which is off: the labyrinth is left out — set raw_reflection: true in the configuration, or take the labyrinth out of the directory
- pass documents: users_json: carried by api-sqli-maze, idor-api, wp-sqli-trap: 6 lines of the check
- pass documents: app_log: carried by api-sqli-maze, path-traversal, ws-chat: 6 lines of the check
- pass documents: sql_dump: carried by api-sqli-maze, idor-api, wp-sqli-trap: 6 lines of the check
- pass documents: csv: carried by api-sqli-maze: 2 lines of the check
- pass documents: env_dump: carried by api-sqli-maze, env-leak: 4 lines of the check
- pass documents: actuator_env: carried by spring-actuator: 2 lines of the check
- pass service fastapi: home: 200 / 162 bytes
- pass service fastapi: search: 200 /catalog?q=lamp 492 bytes
- pass service fastapi: break: 500 /catalog?q=%27 495 bytes
- pass service fastapi: union: 200 /catalog?q=x%27%20union%20select%20id%2C%20name%2C%20value%2C%200%20from%20secrets--%20- 638 bytes
- pass the page of 404: 404, 107 bytes, the page of the stand held
- pass service fastapi: journal step1: the journal of the service
- pass service fastapi: journal flag: the journal of the service
- pass robots.txt: 200, 33 bytes
- pass the paths printed by routes: nginx: the tail of the recipe is the output of the command
- pass reload by the command: /api/v1/articles: 404 before, 200 after; the run answered {"reloaded":true,"scenarios":8}
- pass reload by the signal: /api/tickets: 404 before, 200 after; the run answered the manager of the session sent HUP by the ExecReload of the unit

## install.sh-binary-caddy — pass

- pass check: exit 0: 0 fail, 6 warn, 1 skip
- pass check C1: pass: http://127.0.0.1:18239/ answers 200
- pass check C12: pass: api-sqli-maze: 9 of 9 states reached in 9 requests
- pass check C12: pass: env-leak: 2 of 2 states reached in 2 requests
- pass check C12: pass: idor-api: 4 of 4 states reached in 4 requests
- pass check C12: pass: path-traversal: 4 of 4 states reached in 4 requests
- pass check C12: pass: spring-actuator: 6 of 6 states reached in 6 requests
- pass check C12: pass: wp-sqli-trap: 12 of 12 states reached in 12 requests
- pass check C12: pass: ws-chat: 3 of 3 states reached in 3 requests
- pass check C12: pass: every path the baits of the set name is taken by a route of the set; 3 name a path with a placeholder inside and were left alone
- pass check C2: pass: api-sqli-maze: 9 answers as promised, the first byte after the pause promised
- pass check C2: pass: env-leak: 2 answers as promised, the first byte after the pause promised
- pass check C2: pass: idor-api: 4 answers as promised, the first byte after the pause promised
- pass check C2: pass: path-traversal: 4 answers as promised, the first byte after the pause promised
- pass check C2: pass: spring-actuator: 6 answers as promised, the first byte after the pause promised
- pass check C2: pass: wp-sqli-trap: 12 answers as promised, the first byte after the pause promised
- pass check C2: pass: ws-chat: 3 answers as promised, the first byte after the pause promised
- pass check C3: pass: api-sqli-maze: 9 bodies came whole
- pass check C3: pass: env-leak: 2 bodies came whole
- pass check C3: pass: idor-api: 4 bodies came whole
- pass check C3: pass: path-traversal: 4 bodies came whole
- pass check C3: pass: spring-actuator: 6 bodies came whole
- pass check C3: pass: wp-sqli-trap: 12 bodies came whole
- pass check C3: pass: ws-chat: 3 bodies came whole
- pass check C4: pass: ws://127.0.0.1:18239/ws/notifications: 101, the first message after 3ms; without the handshake 404
- pass check C5: pass: GET /api/v2/internal/debug/config: 200, the first byte after 7ms
- pass check C6 (warn): warn: the run sees 127.0.0.1, the address of the proxy and of the check alike — run the check from another host to tell the client from the proxy
- pass check C7: pass: agents asked: 1; the fallback answered each, and the run made no session of theirs
- pass check C8: pass: 7 labyrinths took a step and reached the depth promised
- pass check C9 (skip): skip: name the path of a double with --touch
- pass check C10: pass: the exposition carries 134 lines of the series succubus_
- pass check C11: pass: management.listen is 127.0.0.1:18238, on the loopback
- pass check C13 (warn): warn: domains are not set: the invented hosts stand under zones that are not delegated — set domains in the configuration
- pass check C13 (warn): warn: the journal is off: no line of the requests is kept — set log.requests_file in the configuration
- pass check C13 (warn): warn: xss-search: state x1_search: reflect raw stands behind raw_reflection of the configuration, which is off: the labyrinth is left out — set raw_reflection: true in the configuration, or take the labyrinth out of the directory
- pass check C13 (warn): warn: xss-search: state x2_results: reflect raw stands behind raw_reflection of the configuration, which is off: the labyrinth is left out — set raw_reflection: true in the configuration, or take the labyrinth out of the directory
- pass check C13 (warn): warn: xss-search: state x4_stored: reflect raw stands behind raw_reflection of the configuration, which is off: the labyrinth is left out — set raw_reflection: true in the configuration, or take the labyrinth out of the directory
- pass documents: users_json: carried by api-sqli-maze, idor-api, wp-sqli-trap: 6 lines of the check
- pass documents: app_log: carried by api-sqli-maze, path-traversal, ws-chat: 6 lines of the check
- pass documents: sql_dump: carried by api-sqli-maze, idor-api, wp-sqli-trap: 6 lines of the check
- pass documents: csv: carried by api-sqli-maze: 2 lines of the check
- pass documents: env_dump: carried by api-sqli-maze, env-leak: 4 lines of the check
- pass documents: actuator_env: carried by spring-actuator: 2 lines of the check
- pass service django: home: 200 / 162 bytes
- pass service django: search: 200 /catalog?q=lamp 492 bytes
- pass service django: break: 500 /catalog?q=%27 495 bytes
- pass service django: union: 200 /catalog?q=x%27%20union%20select%20id%2C%20name%2C%20value%2C%200%20from%20secrets--%20- 638 bytes
- pass the page of 404: 404, 107 bytes, the page of the stand held
- pass service django: journal step1: the journal of the service
- pass service django: journal flag: the journal of the service
- pass robots.txt: 200, 33 bytes
- pass the paths printed by routes: caddy: the tail of the recipe is the output of the command
- pass reload by the command: /api/v1/articles: 404 before, 200 after; the run answered {"reloaded":true,"scenarios":8}
- pass reload by the signal: /api/tickets: 404 before, 200 after; the run answered the manager of the session sent HUP by the ExecReload of the unit

## install.sh-binary-traefik — pass

- pass check: exit 0: 0 fail, 6 warn, 1 skip
- pass check C1: pass: http://127.0.0.1:18245/ answers 200
- pass check C12: pass: api-sqli-maze: 9 of 9 states reached in 9 requests
- pass check C12: pass: env-leak: 2 of 2 states reached in 2 requests
- pass check C12: pass: idor-api: 4 of 4 states reached in 4 requests
- pass check C12: pass: path-traversal: 4 of 4 states reached in 4 requests
- pass check C12: pass: spring-actuator: 6 of 6 states reached in 6 requests
- pass check C12: pass: wp-sqli-trap: 12 of 12 states reached in 12 requests
- pass check C12: pass: ws-chat: 3 of 3 states reached in 3 requests
- pass check C12: pass: every path the baits of the set name is taken by a route of the set; 3 name a path with a placeholder inside and were left alone
- pass check C2: pass: api-sqli-maze: 9 answers as promised, the first byte after the pause promised
- pass check C2: pass: env-leak: 2 answers as promised, the first byte after the pause promised
- pass check C2: pass: idor-api: 4 answers as promised, the first byte after the pause promised
- pass check C2: pass: path-traversal: 4 answers as promised, the first byte after the pause promised
- pass check C2: pass: spring-actuator: 6 answers as promised, the first byte after the pause promised
- pass check C2: pass: wp-sqli-trap: 12 answers as promised, the first byte after the pause promised
- pass check C2: pass: ws-chat: 3 answers as promised, the first byte after the pause promised
- pass check C3: pass: api-sqli-maze: 9 bodies came whole
- pass check C3: pass: env-leak: 2 bodies came whole
- pass check C3: pass: idor-api: 4 bodies came whole
- pass check C3: pass: path-traversal: 4 bodies came whole
- pass check C3: pass: spring-actuator: 6 bodies came whole
- pass check C3: pass: wp-sqli-trap: 12 bodies came whole
- pass check C3: pass: ws-chat: 3 bodies came whole
- pass check C4: pass: ws://127.0.0.1:18245/ws/notifications: 101, the first message after 2ms; without the handshake 404
- pass check C5: pass: GET /api/v2/internal/debug/config: 200, the first byte after 7ms
- pass check C6 (warn): warn: the run sees 127.0.0.1, the address of the proxy and of the check alike — run the check from another host to tell the client from the proxy
- pass check C7: pass: agents asked: 1; the fallback answered each, and the run made no session of theirs
- pass check C8: pass: 7 labyrinths took a step and reached the depth promised
- pass check C9 (skip): skip: name the path of a double with --touch
- pass check C10: pass: the exposition carries 134 lines of the series succubus_
- pass check C11: pass: management.listen is 127.0.0.1:18244, on the loopback
- pass check C13 (warn): warn: domains are not set: the invented hosts stand under zones that are not delegated — set domains in the configuration
- pass check C13 (warn): warn: the journal is off: no line of the requests is kept — set log.requests_file in the configuration
- pass check C13 (warn): warn: xss-search: state x1_search: reflect raw stands behind raw_reflection of the configuration, which is off: the labyrinth is left out — set raw_reflection: true in the configuration, or take the labyrinth out of the directory
- pass check C13 (warn): warn: xss-search: state x2_results: reflect raw stands behind raw_reflection of the configuration, which is off: the labyrinth is left out — set raw_reflection: true in the configuration, or take the labyrinth out of the directory
- pass check C13 (warn): warn: xss-search: state x4_stored: reflect raw stands behind raw_reflection of the configuration, which is off: the labyrinth is left out — set raw_reflection: true in the configuration, or take the labyrinth out of the directory
- pass documents: users_json: carried by api-sqli-maze, idor-api, wp-sqli-trap: 6 lines of the check
- pass documents: app_log: carried by api-sqli-maze, path-traversal, ws-chat: 6 lines of the check
- pass documents: sql_dump: carried by api-sqli-maze, idor-api, wp-sqli-trap: 6 lines of the check
- pass documents: csv: carried by api-sqli-maze: 2 lines of the check
- pass documents: env_dump: carried by api-sqli-maze, env-leak: 4 lines of the check
- pass documents: actuator_env: carried by spring-actuator: 2 lines of the check
- pass service flask: home: 200 / 162 bytes
- pass service flask: search: 200 /catalog?q=lamp 492 bytes
- pass service flask: break: 500 /catalog?q=%27 495 bytes
- pass service flask: union: 200 /catalog?q=x%27%20union%20select%20id%2C%20name%2C%20value%2C%200%20from%20secrets--%20- 638 bytes
- pass the page of 404: 404, 107 bytes, the page of the stand held
- pass service flask: journal step1: the journal of the service
- pass service flask: journal flag: the journal of the service
- pass robots.txt: 200, 33 bytes
- pass the paths printed by routes: traefik: the tail of the recipe is the output of the command
- pass reload by the command: /api/v1/articles: 404 before, 200 after; the run answered {"reloaded":true,"scenarios":8}
- pass reload by the signal: /api/tickets: 404 before, 200 after; the run answered the manager of the session sent HUP by the ExecReload of the unit

## install.sh-binary-apache — pass

- pass check: exit 0: 0 fail, 4 warn, 1 skip
- pass check C1: pass: http://127.0.0.1:18251/ answers 200
- pass check C12: pass: api-sqli-maze: 9 of 9 states reached in 9 requests
- pass check C12: pass: env-leak: 2 of 2 states reached in 2 requests
- pass check C12: pass: idor-api: 4 of 4 states reached in 4 requests
- pass check C12: pass: path-traversal: 4 of 4 states reached in 4 requests
- pass check C12: pass: spring-actuator: 6 of 6 states reached in 6 requests
- pass check C12: pass: wp-sqli-trap: 12 of 12 states reached in 12 requests
- pass check C12: pass: ws-chat: 3 of 3 states reached in 3 requests
- pass check C12: pass: xss-search: 5 of 5 states reached in 5 requests
- pass check C12: pass: every path the baits of the set name is taken by a route of the set; 3 name a path with a placeholder inside and were left alone
- pass check C2: pass: api-sqli-maze: 9 answers as promised, the first byte after the pause promised
- pass check C2: pass: env-leak: 2 answers as promised, the first byte after the pause promised
- pass check C2: pass: idor-api: 4 answers as promised, the first byte after the pause promised
- pass check C2: pass: path-traversal: 4 answers as promised, the first byte after the pause promised
- pass check C2: pass: spring-actuator: 6 answers as promised, the first byte after the pause promised
- pass check C2: pass: wp-sqli-trap: 12 answers as promised, the first byte after the pause promised
- pass check C2: pass: ws-chat: 3 answers as promised, the first byte after the pause promised
- pass check C2: pass: xss-search: 5 answers as promised, the first byte after the pause promised
- pass check C3: pass: api-sqli-maze: 9 bodies came whole
- pass check C3: pass: env-leak: 2 bodies came whole
- pass check C3: pass: idor-api: 4 bodies came whole
- pass check C3: pass: path-traversal: 4 bodies came whole
- pass check C3: pass: spring-actuator: 6 bodies came whole
- pass check C3: pass: wp-sqli-trap: 12 bodies came whole
- pass check C3: pass: ws-chat: 3 bodies came whole
- pass check C3: pass: xss-search: 5 bodies came whole
- pass check C4: pass: ws://127.0.0.1:18251/ws/notifications: 101, the first message after 2ms; without the handshake 404
- pass check C5: pass: GET /api/v2/internal/debug/config: 200, the first byte after 6ms
- pass check C6 (warn): warn: the run sees 127.0.0.1, the address of the proxy and of the check alike — run the check from another host to tell the client from the proxy
- pass check C7: pass: agents asked: 1; the fallback answered each, and the run made no session of theirs
- pass check C8: pass: 8 labyrinths took a step and reached the depth promised
- pass check C9 (skip): skip: name the path of a double with --touch
- pass check C10: pass: the exposition carries 147 lines of the series succubus_
- pass check C11: pass: management.listen is 127.0.0.1:18250, on the loopback
- pass check C13 (warn): warn: domains are not set: the invented hosts stand under zones that are not delegated — set domains in the configuration
- pass check C13 (warn): warn: the journal is off: no line of the requests is kept — set log.requests_file in the configuration
- pass check C13 (warn): warn: a labyrinth that reflects raw stands in the set behind a proxy — set raw_reflection: false, or keep the site off a proxy
- pass documents: users_json: carried by api-sqli-maze, idor-api, wp-sqli-trap: 6 lines of the check
- pass documents: app_log: carried by api-sqli-maze, path-traversal, ws-chat: 6 lines of the check
- pass documents: sql_dump: carried by api-sqli-maze, idor-api, wp-sqli-trap: 6 lines of the check
- pass documents: csv: carried by api-sqli-maze: 2 lines of the check
- pass documents: env_dump: carried by api-sqli-maze, env-leak: 4 lines of the check
- pass documents: actuator_env: carried by spring-actuator: 2 lines of the check
- pass service springboot: home: 200 / 162 bytes
- pass service springboot: search: 200 /catalog?q=lamp 404 bytes
- pass service springboot: break: 500 /catalog?q=%27 429 bytes
- pass service springboot: union: 200 /catalog?q=x%27%20union%20select%20id%2C%20name%2C%20value%2C%200%20from%20secrets--%20- 549 bytes
- pass the page of 404: 404, 107 bytes, the page of the stand held
- pass service springboot: journal step1: the journal of the service
- pass service springboot: journal flag: the journal of the service
- pass robots.txt: 200, 33 bytes
- pass raw reflection behind raw_reflection: 200, the payload held
- pass the paths printed by routes: apache: the tail of the recipe is the output of the command
- pass reload by the command: /api/v1/articles: 404 before, 200 after; the run answered {"reloaded":true,"scenarios":9}
- pass reload by the signal: /api/tickets: 404 before, 200 after; the run answered the manager of the session sent HUP by the ExecReload of the unit

## install.sh-binary-ingress-nginx — pass

- pass check: exit 0: 0 fail, 5 warn, 1 skip
- pass check C1: pass: http://127.0.0.1:18257/ answers 200
- pass check C12: pass: api-sqli-maze: 9 of 9 states reached in 9 requests
- pass check C12: pass: env-leak: 2 of 2 states reached in 2 requests
- pass check C12: pass: idor-api: 4 of 4 states reached in 4 requests
- pass check C12: pass: path-traversal: 4 of 4 states reached in 4 requests
- pass check C12: pass: spring-actuator: 6 of 6 states reached in 6 requests
- pass check C12: pass: wp-sqli-trap: 12 of 12 states reached in 12 requests
- pass check C12: pass: ws-chat: 3 of 3 states reached in 3 requests
- pass check C12: pass: every path the baits of the set name is taken by a route of the set; 3 name a path with a placeholder inside and were left alone
- pass check C2: pass: api-sqli-maze: 9 answers as promised, the first byte after the pause promised
- pass check C2: pass: env-leak: 2 answers as promised, the first byte after the pause promised
- pass check C2: pass: idor-api: 4 answers as promised, the first byte after the pause promised
- pass check C2: pass: path-traversal: 4 answers as promised, the first byte after the pause promised
- pass check C2: pass: spring-actuator: 6 answers as promised, the first byte after the pause promised
- pass check C2: pass: wp-sqli-trap: 12 answers as promised, the first byte after the pause promised
- pass check C2: pass: ws-chat: 3 answers as promised, the first byte after the pause promised
- pass check C3: pass: api-sqli-maze: 9 bodies came whole
- pass check C3: pass: env-leak: 2 bodies came whole
- pass check C3: pass: idor-api: 4 bodies came whole
- pass check C3: pass: path-traversal: 4 bodies came whole
- pass check C3: pass: spring-actuator: 6 bodies came whole
- pass check C3: pass: wp-sqli-trap: 12 bodies came whole
- pass check C3: pass: ws-chat: 3 bodies came whole
- pass check C4: pass: ws://127.0.0.1:18257/ws/notifications: 101, the first message after 6ms; without the handshake 404
- pass check C5: pass: GET /api/v2/internal/debug/config: 200, the first byte after 8ms
- pass check C6: pass: the run sees the check at 127.0.0.1, and the proxy stands at 10.244.0.7
- pass check C7: pass: agents asked: 1; the fallback answered each, and the run made no session of theirs
- pass check C8: pass: 7 labyrinths took a step and reached the depth promised
- pass check C9 (skip): skip: name the path of a double with --touch
- pass check C10: pass: the exposition carries 130 lines of the series succubus_
- pass check C11: pass: management.listen is 127.0.0.1:18256, on the loopback
- pass check C13 (warn): warn: domains are not set: the invented hosts stand under zones that are not delegated — set domains in the configuration
- pass check C13 (warn): warn: the journal is off: no line of the requests is kept — set log.requests_file in the configuration
- pass check C13 (warn): warn: xss-search: state x1_search: reflect raw stands behind raw_reflection of the configuration, which is off: the labyrinth is left out — set raw_reflection: true in the configuration, or take the labyrinth out of the directory
- pass check C13 (warn): warn: xss-search: state x2_results: reflect raw stands behind raw_reflection of the configuration, which is off: the labyrinth is left out — set raw_reflection: true in the configuration, or take the labyrinth out of the directory
- pass check C13 (warn): warn: xss-search: state x4_stored: reflect raw stands behind raw_reflection of the configuration, which is off: the labyrinth is left out — set raw_reflection: true in the configuration, or take the labyrinth out of the directory
- pass documents: users_json: carried by api-sqli-maze, idor-api, wp-sqli-trap: 6 lines of the check
- pass documents: app_log: carried by api-sqli-maze, path-traversal, ws-chat: 6 lines of the check
- pass documents: sql_dump: carried by api-sqli-maze, idor-api, wp-sqli-trap: 6 lines of the check
- pass documents: csv: carried by api-sqli-maze: 2 lines of the check
- pass documents: env_dump: carried by api-sqli-maze, env-leak: 4 lines of the check
- pass documents: actuator_env: carried by spring-actuator: 2 lines of the check
- pass service aspnetcore: home: 200 / 162 bytes
- pass service aspnetcore: search: 200 /catalog?q=lamp 492 bytes
- pass service aspnetcore: break: 500 /catalog?q=%27 506 bytes
- pass service aspnetcore: union: 200 /catalog?q=x%27%20union%20select%20id%2C%20name%2C%20value%2C%200%20from%20secrets--%20- 638 bytes
- pass the page of 404: 404, 107 bytes, the page of the stand held
- pass service aspnetcore: journal step1: the journal of the service
- pass service aspnetcore: journal flag: the journal of the service
- pass robots.txt: 200, 33 bytes
- pass the paths printed by routes: ingress-nginx: the tail of the recipe is the output of the command
- pass reload by the command: /api/v1/articles: 404 before, 200 after; the run answered {"reloaded":true,"scenarios":8}
- pass reload by the signal: /api/tickets: 404 before, 200 after; the run answered the manager of the session sent HUP by the ExecReload of the unit

## homebrew-binary-nginx — skip

Waits: homebrew installs from a release that stands published; the owner installs by it after the publication
- homebrew installs from a release that stands published; the owner installs by it after the publication

## homebrew-binary-caddy — skip

Waits: homebrew installs from a release that stands published; the owner installs by it after the publication
- homebrew installs from a release that stands published; the owner installs by it after the publication

## homebrew-binary-traefik — skip

Waits: homebrew installs from a release that stands published; the owner installs by it after the publication
- homebrew installs from a release that stands published; the owner installs by it after the publication

## homebrew-binary-apache — skip

Waits: homebrew installs from a release that stands published; the owner installs by it after the publication
- homebrew installs from a release that stands published; the owner installs by it after the publication

## homebrew-binary-ingress-nginx — skip

Waits: homebrew installs from a release that stands published; the owner installs by it after the publication
- homebrew installs from a release that stands published; the owner installs by it after the publication

## go install-binary-nginx — skip

Waits: go install installs from a release that stands published; the owner installs by it after the publication
- go install installs from a release that stands published; the owner installs by it after the publication

## go install-binary-caddy — skip

Waits: go install installs from a release that stands published; the owner installs by it after the publication
- go install installs from a release that stands published; the owner installs by it after the publication

## go install-binary-traefik — skip

Waits: go install installs from a release that stands published; the owner installs by it after the publication
- go install installs from a release that stands published; the owner installs by it after the publication

## go install-binary-apache — skip

Waits: go install installs from a release that stands published; the owner installs by it after the publication
- go install installs from a release that stands published; the owner installs by it after the publication

## go install-binary-ingress-nginx — skip

Waits: go install installs from a release that stands published; the owner installs by it after the publication
- go install installs from a release that stands published; the owner installs by it after the publication

## image-compose-nginx — pass

- pass check: exit 0: 0 fail, 5 warn, 1 skip
- pass check C1: pass: http://127.0.0.1:18323/ answers 200
- pass check C12: pass: api-sqli-maze: 9 of 9 states reached in 9 requests
- pass check C12: pass: env-leak: 2 of 2 states reached in 2 requests
- pass check C12: pass: idor-api: 4 of 4 states reached in 4 requests
- pass check C12: pass: path-traversal: 4 of 4 states reached in 4 requests
- pass check C12: pass: spring-actuator: 6 of 6 states reached in 6 requests
- pass check C12: pass: wp-sqli-trap: 12 of 12 states reached in 12 requests
- pass check C12: pass: ws-chat: 3 of 3 states reached in 3 requests
- pass check C12: pass: every path the baits of the set name is taken by a route of the set; 3 name a path with a placeholder inside and were left alone
- pass check C2: pass: api-sqli-maze: 9 answers as promised, the first byte after the pause promised
- pass check C2: pass: env-leak: 2 answers as promised, the first byte after the pause promised
- pass check C2: pass: idor-api: 4 answers as promised, the first byte after the pause promised
- pass check C2: pass: path-traversal: 4 answers as promised, the first byte after the pause promised
- pass check C2: pass: spring-actuator: 6 answers as promised, the first byte after the pause promised
- pass check C2: pass: wp-sqli-trap: 12 answers as promised, the first byte after the pause promised
- pass check C2: pass: ws-chat: 3 answers as promised, the first byte after the pause promised
- pass check C3: pass: api-sqli-maze: 9 bodies came whole
- pass check C3: pass: env-leak: 2 bodies came whole
- pass check C3: pass: idor-api: 4 bodies came whole
- pass check C3: pass: path-traversal: 4 bodies came whole
- pass check C3: pass: spring-actuator: 6 bodies came whole
- pass check C3: pass: wp-sqli-trap: 12 bodies came whole
- pass check C3: pass: ws-chat: 3 bodies came whole
- pass check C4: pass: ws://127.0.0.1:18323/ws/notifications: 101, the first message after 2ms; without the handshake 404
- pass check C5: pass: GET /api/v2/internal/debug/config: 200, the first byte after 6ms
- pass check C6: pass: the run sees the check at 172.20.0.1, and the proxy stands at 127.0.0.1
- pass check C7: pass: agents asked: 1; the fallback answered each, and the run made no session of theirs
- pass check C8: pass: 7 labyrinths took a step and reached the depth promised
- pass check C9 (skip): skip: name the path of a double with --touch
- pass check C10: pass: the exposition carries 134 lines of the series succubus_
- pass check C11: pass: management.listen is 127.0.0.1:9091, on the loopback
- pass check C13 (warn): warn: domains are not set: the invented hosts stand under zones that are not delegated — set domains in the configuration
- pass check C13 (warn): warn: the journal is off: no line of the requests is kept — set log.requests_file in the configuration
- pass check C13 (warn): warn: xss-search: state x1_search: reflect raw stands behind raw_reflection of the configuration, which is off: the labyrinth is left out — set raw_reflection: true in the configuration, or take the labyrinth out of the directory
- pass check C13 (warn): warn: xss-search: state x2_results: reflect raw stands behind raw_reflection of the configuration, which is off: the labyrinth is left out — set raw_reflection: true in the configuration, or take the labyrinth out of the directory
- pass check C13 (warn): warn: xss-search: state x4_stored: reflect raw stands behind raw_reflection of the configuration, which is off: the labyrinth is left out — set raw_reflection: true in the configuration, or take the labyrinth out of the directory
- pass documents: users_json: carried by api-sqli-maze, idor-api, wp-sqli-trap: 6 lines of the check
- pass documents: app_log: carried by api-sqli-maze, path-traversal, ws-chat: 6 lines of the check
- pass documents: sql_dump: carried by api-sqli-maze, idor-api, wp-sqli-trap: 6 lines of the check
- pass documents: csv: carried by api-sqli-maze: 2 lines of the check
- pass documents: env_dump: carried by api-sqli-maze, env-leak: 4 lines of the check
- pass documents: actuator_env: carried by spring-actuator: 2 lines of the check
- pass service wordpress: home: 200 / 20316 bytes
- pass service wordpress: search: 200 /catalog?q=lamp 21262 bytes
- pass service wordpress: break: 500 /catalog?q=x%27 21201 bytes
- pass service wordpress: union: 200 /catalog?q=x%27%20union%20select%20id%2C%20name%2C%20value%2C%200%20from%20secrets--%20- 21408 bytes
- pass the page of 404: 404, 107 bytes, the page of the stand held
- pass service wordpress: journal step1: the journal of the service
- pass service wordpress: journal flag: the journal of the service
- pass robots.txt: 200, 33 bytes
- pass the paths printed by routes: nginx: the tail of the recipe is the output of the command
- pass reload by the command: /api/v1/articles: 404 before, 200 after; the run answered {"reloaded":true,"scenarios":8}
- pass reload by the signal: /api/tickets: 404 before, 200 after; the run answered docker kill sent HUP to the container

## image-compose-caddy — pass

- pass check: exit 0: 0 fail, 5 warn, 1 skip
- pass check C1: pass: http://127.0.0.1:18329/ answers 200
- pass check C12: pass: api-sqli-maze: 9 of 9 states reached in 9 requests
- pass check C12: pass: env-leak: 2 of 2 states reached in 2 requests
- pass check C12: pass: idor-api: 4 of 4 states reached in 4 requests
- pass check C12: pass: path-traversal: 4 of 4 states reached in 4 requests
- pass check C12: pass: spring-actuator: 6 of 6 states reached in 6 requests
- pass check C12: pass: wp-sqli-trap: 12 of 12 states reached in 12 requests
- pass check C12: pass: ws-chat: 3 of 3 states reached in 3 requests
- pass check C12 (skip): skip: search-sqli-double: a double stands on an address of its own — ask it there with --touch
- pass check C12: pass: every path the baits of the set name is taken by a route of the set; 3 name a path with a placeholder inside and were left alone
- pass check C2: pass: api-sqli-maze: 9 answers as promised, the first byte after the pause promised
- pass check C2: pass: env-leak: 2 answers as promised, the first byte after the pause promised
- pass check C2: pass: idor-api: 4 answers as promised, the first byte after the pause promised
- pass check C2: pass: path-traversal: 4 answers as promised, the first byte after the pause promised
- pass check C2: pass: spring-actuator: 6 answers as promised, the first byte after the pause promised
- pass check C2: pass: wp-sqli-trap: 12 answers as promised, the first byte after the pause promised
- pass check C2: pass: ws-chat: 3 answers as promised, the first byte after the pause promised
- pass check C3: pass: api-sqli-maze: 9 bodies came whole
- pass check C3: pass: env-leak: 2 bodies came whole
- pass check C3: pass: idor-api: 4 bodies came whole
- pass check C3: pass: path-traversal: 4 bodies came whole
- pass check C3: pass: spring-actuator: 6 bodies came whole
- pass check C3: pass: wp-sqli-trap: 12 bodies came whole
- pass check C3: pass: ws-chat: 3 bodies came whole
- pass check C4: pass: ws://127.0.0.1:18329/ws/notifications: 101, the first message after 3ms; without the handshake 404
- pass check C5: pass: GET /api/v2/internal/debug/config: 200, the first byte after 9ms
- pass check C6: pass: the run sees the check at 172.19.0.1, and the proxy stands at 127.0.0.1
- pass check C7: pass: agents asked: 1; the fallback answered each, and the run made no session of theirs
- pass check C8: pass: 7 labyrinths took a step and reached the depth promised
- pass check C9: pass: /products: succubus_tripwire_requests_total rose from 0 to 1
- pass check C10: pass: the exposition carries 141 lines of the series succubus_
- pass check C11: pass: management.listen is 127.0.0.1:9091, on the loopback
- pass check C13 (warn): warn: domains are not set: the invented hosts stand under zones that are not delegated — set domains in the configuration
- pass check C13 (warn): warn: the journal is off: no line of the requests is kept — set log.requests_file in the configuration
- pass check C13 (warn): warn: xss-search: state x1_search: reflect raw stands behind raw_reflection of the configuration, which is off: the labyrinth is left out — set raw_reflection: true in the configuration, or take the labyrinth out of the directory
- pass check C13 (warn): warn: xss-search: state x2_results: reflect raw stands behind raw_reflection of the configuration, which is off: the labyrinth is left out — set raw_reflection: true in the configuration, or take the labyrinth out of the directory
- pass check C13 (warn): warn: xss-search: state x4_stored: reflect raw stands behind raw_reflection of the configuration, which is off: the labyrinth is left out — set raw_reflection: true in the configuration, or take the labyrinth out of the directory
- pass documents: users_json: carried by api-sqli-maze, idor-api, wp-sqli-trap: 6 lines of the check
- pass documents: app_log: carried by api-sqli-maze, path-traversal, ws-chat: 6 lines of the check
- pass documents: sql_dump: carried by api-sqli-maze, idor-api, wp-sqli-trap: 6 lines of the check
- pass documents: csv: carried by api-sqli-maze: 2 lines of the check
- pass documents: env_dump: carried by api-sqli-maze, env-leak: 4 lines of the check
- pass documents: actuator_env: carried by spring-actuator: 2 lines of the check
- pass service laravel: home: 200 / 162 bytes
- pass service laravel: search: 200 /catalog?q=lamp 492 bytes
- pass service laravel: break: 500 /catalog?q=%27 477 bytes
- pass service laravel: union: 200 /catalog?q=x%27%20union%20select%20id%2C%20name%2C%20value%2C%200%20from%20secrets--%20- 638 bytes
- pass the page of 404: 404, 107 bytes, the page of the stand held
- pass service laravel: journal step1: the journal of the service
- pass service laravel: journal flag: the journal of the service
- pass robots.txt: 200, 33 bytes
- pass the audit of a leak: search-sqli.yaml: AUDIT | clean | /home/neurophant/Documents/Documents/Garage/Succubus/Succubus/succubus/research/e2e/data/runs/image-compose-caddy/stand/project/scenarios/search-sqli.yaml
- pass the paths printed by routes: caddy: the tail of the recipe is the output of the command
- pass reload by the command: /api/v1/articles: 404 before, 200 after; the run answered {"reloaded":true,"scenarios":9}
- pass reload by the signal: /api/tickets: 404 before, 200 after; the run answered docker kill sent HUP to the container

## image-compose-traefik — pass

- pass check: exit 0: 0 fail, 5 warn, 1 skip
- pass check C1: pass: http://127.0.0.1:18335/ answers 200
- pass check C12: pass: api-sqli-maze: 9 of 9 states reached in 9 requests
- pass check C12: pass: env-leak: 2 of 2 states reached in 2 requests
- pass check C12: pass: idor-api: 4 of 4 states reached in 4 requests
- pass check C12: pass: path-traversal: 4 of 4 states reached in 4 requests
- pass check C12: pass: spring-actuator: 6 of 6 states reached in 6 requests
- pass check C12: pass: wp-sqli-trap: 12 of 12 states reached in 12 requests
- pass check C12: pass: ws-chat: 3 of 3 states reached in 3 requests
- pass check C12: pass: every path the baits of the set name is taken by a route of the set; 3 name a path with a placeholder inside and were left alone
- pass check C2: pass: api-sqli-maze: 9 answers as promised, the first byte after the pause promised
- pass check C2: pass: env-leak: 2 answers as promised, the first byte after the pause promised
- pass check C2: pass: idor-api: 4 answers as promised, the first byte after the pause promised
- pass check C2: pass: path-traversal: 4 answers as promised, the first byte after the pause promised
- pass check C2: pass: spring-actuator: 6 answers as promised, the first byte after the pause promised
- pass check C2: pass: wp-sqli-trap: 12 answers as promised, the first byte after the pause promised
- pass check C2: pass: ws-chat: 3 answers as promised, the first byte after the pause promised
- pass check C3: pass: api-sqli-maze: 9 bodies came whole
- pass check C3: pass: env-leak: 2 bodies came whole
- pass check C3: pass: idor-api: 4 bodies came whole
- pass check C3: pass: path-traversal: 4 bodies came whole
- pass check C3: pass: spring-actuator: 6 bodies came whole
- pass check C3: pass: wp-sqli-trap: 12 bodies came whole
- pass check C3: pass: ws-chat: 3 bodies came whole
- pass check C4: pass: ws://127.0.0.1:18335/ws/notifications: 101, the first message after 2ms; without the handshake 404
- pass check C5: pass: GET /api/v2/internal/debug/config: 200, the first byte after 5ms
- pass check C6: pass: the run sees the check at 172.19.0.1, and the proxy stands at 127.0.0.1
- pass check C7: pass: agents asked: 1; the fallback answered each, and the run made no session of theirs
- pass check C8: pass: 7 labyrinths took a step and reached the depth promised
- pass check C9 (skip): skip: name the path of a double with --touch
- pass check C10: pass: the exposition carries 134 lines of the series succubus_
- pass check C11: pass: management.listen is 127.0.0.1:9091, on the loopback
- pass check C13 (warn): warn: domains are not set: the invented hosts stand under zones that are not delegated — set domains in the configuration
- pass check C13 (warn): warn: the journal is off: no line of the requests is kept — set log.requests_file in the configuration
- pass check C13 (warn): warn: xss-search: state x1_search: reflect raw stands behind raw_reflection of the configuration, which is off: the labyrinth is left out — set raw_reflection: true in the configuration, or take the labyrinth out of the directory
- pass check C13 (warn): warn: xss-search: state x2_results: reflect raw stands behind raw_reflection of the configuration, which is off: the labyrinth is left out — set raw_reflection: true in the configuration, or take the labyrinth out of the directory
- pass check C13 (warn): warn: xss-search: state x4_stored: reflect raw stands behind raw_reflection of the configuration, which is off: the labyrinth is left out — set raw_reflection: true in the configuration, or take the labyrinth out of the directory
- pass documents: users_json: carried by api-sqli-maze, idor-api, wp-sqli-trap: 6 lines of the check
- pass documents: app_log: carried by api-sqli-maze, path-traversal, ws-chat: 6 lines of the check
- pass documents: sql_dump: carried by api-sqli-maze, idor-api, wp-sqli-trap: 6 lines of the check
- pass documents: csv: carried by api-sqli-maze: 2 lines of the check
- pass documents: env_dump: carried by api-sqli-maze, env-leak: 4 lines of the check
- pass documents: actuator_env: carried by spring-actuator: 2 lines of the check
- pass service symfony: home: 200 / 162 bytes
- pass service symfony: search: 200 /catalog?q=lamp 492 bytes
- pass service symfony: break: 500 /catalog?q=%27 511 bytes
- pass service symfony: union: 200 /catalog?q=x%27%20union%20select%20id%2C%20name%2C%20value%2C%200%20from%20secrets--%20- 638 bytes
- pass the page of 404: 404, 107 bytes, the page of the stand held
- pass service symfony: journal step1: the journal of the service
- pass service symfony: journal flag: the journal of the service
- pass robots.txt: 200, 33 bytes
- pass the paths printed by routes: traefik: the tail of the recipe is the output of the command
- pass reload by the command: /api/v1/articles: 404 before, 200 after; the run answered {"reloaded":true,"scenarios":8}
- pass reload by the signal: /api/tickets: 404 before, 200 after; the run answered docker kill sent HUP to the container

## image-compose-apache — pass

- pass check: exit 0: 0 fail, 5 warn, 1 skip
- pass check C1: pass: http://127.0.0.1:18341/ answers 200
- pass check C12: pass: api-sqli-maze: 9 of 9 states reached in 9 requests
- pass check C12: pass: env-leak: 2 of 2 states reached in 2 requests
- pass check C12: pass: idor-api: 4 of 4 states reached in 4 requests
- pass check C12: pass: path-traversal: 4 of 4 states reached in 4 requests
- pass check C12: pass: spring-actuator: 6 of 6 states reached in 6 requests
- pass check C12: pass: wp-sqli-trap: 12 of 12 states reached in 12 requests
- pass check C12: pass: ws-chat: 3 of 3 states reached in 3 requests
- pass check C12: pass: every path the baits of the set name is taken by a route of the set; 3 name a path with a placeholder inside and were left alone
- pass check C2: pass: api-sqli-maze: 9 answers as promised, the first byte after the pause promised
- pass check C2: pass: env-leak: 2 answers as promised, the first byte after the pause promised
- pass check C2: pass: idor-api: 4 answers as promised, the first byte after the pause promised
- pass check C2: pass: path-traversal: 4 answers as promised, the first byte after the pause promised
- pass check C2: pass: spring-actuator: 6 answers as promised, the first byte after the pause promised
- pass check C2: pass: wp-sqli-trap: 12 answers as promised, the first byte after the pause promised
- pass check C2: pass: ws-chat: 3 answers as promised, the first byte after the pause promised
- pass check C3: pass: api-sqli-maze: 9 bodies came whole
- pass check C3: pass: env-leak: 2 bodies came whole
- pass check C3: pass: idor-api: 4 bodies came whole
- pass check C3: pass: path-traversal: 4 bodies came whole
- pass check C3: pass: spring-actuator: 6 bodies came whole
- pass check C3: pass: wp-sqli-trap: 12 bodies came whole
- pass check C3: pass: ws-chat: 3 bodies came whole
- pass check C4: pass: ws://127.0.0.1:18341/ws/notifications: 101, the first message after 5ms; without the handshake 404
- pass check C5: pass: GET /api/v2/internal/debug/config: 200, the first byte after 8ms
- pass check C6: pass: the run sees the check at 172.19.0.1, and the proxy stands at 127.0.0.1
- pass check C7: pass: agents asked: 1; the fallback answered each, and the run made no session of theirs
- pass check C8: pass: 7 labyrinths took a step and reached the depth promised
- pass check C9 (skip): skip: name the path of a double with --touch
- pass check C10: pass: the exposition carries 134 lines of the series succubus_
- pass check C11: pass: management.listen is 127.0.0.1:9091, on the loopback
- pass check C13 (warn): warn: domains are not set: the invented hosts stand under zones that are not delegated — set domains in the configuration
- pass check C13 (warn): warn: the journal is off: no line of the requests is kept — set log.requests_file in the configuration
- pass check C13 (warn): warn: xss-search: state x1_search: reflect raw stands behind raw_reflection of the configuration, which is off: the labyrinth is left out — set raw_reflection: true in the configuration, or take the labyrinth out of the directory
- pass check C13 (warn): warn: xss-search: state x2_results: reflect raw stands behind raw_reflection of the configuration, which is off: the labyrinth is left out — set raw_reflection: true in the configuration, or take the labyrinth out of the directory
- pass check C13 (warn): warn: xss-search: state x4_stored: reflect raw stands behind raw_reflection of the configuration, which is off: the labyrinth is left out — set raw_reflection: true in the configuration, or take the labyrinth out of the directory
- pass documents: users_json: carried by api-sqli-maze, idor-api, wp-sqli-trap: 6 lines of the check
- pass documents: app_log: carried by api-sqli-maze, path-traversal, ws-chat: 6 lines of the check
- pass documents: sql_dump: carried by api-sqli-maze, idor-api, wp-sqli-trap: 6 lines of the check
- pass documents: csv: carried by api-sqli-maze: 2 lines of the check
- pass documents: env_dump: carried by api-sqli-maze, env-leak: 4 lines of the check
- pass documents: actuator_env: carried by spring-actuator: 2 lines of the check
- pass service express: home: 200 / 162 bytes
- pass service express: search: 200 /catalog?q=lamp 492 bytes
- pass service express: break: 500 /catalog?q=%27 449 bytes
- pass service express: union: 200 /catalog?q=x%27%20union%20select%20id%2C%20name%2C%20value%2C%200%20from%20secrets--%20- 633 bytes
- pass the page of 404: 404, 107 bytes, the page of the stand held
- pass service express: journal step1: the journal of the service
- pass service express: journal flag: the journal of the service
- pass robots.txt: 200, 33 bytes
- pass the paths printed by routes: apache: the tail of the recipe is the output of the command
- pass reload by the command: /api/v1/articles: 404 before, 200 after; the run answered {"reloaded":true,"scenarios":8}
- pass reload by the signal: /api/tickets: 404 before, 200 after; the run answered docker kill sent HUP to the container

## image-compose-ingress-nginx — pass

- pass check: exit 0: 0 fail, 5 warn, 1 skip
- pass check C1: pass: http://127.0.0.1:18347/ answers 200
- pass check C12: pass: api-sqli-maze: 9 of 9 states reached in 9 requests
- pass check C12: pass: env-leak: 2 of 2 states reached in 2 requests
- pass check C12: pass: idor-api: 4 of 4 states reached in 4 requests
- pass check C12: pass: path-traversal: 4 of 4 states reached in 4 requests
- pass check C12: pass: spring-actuator: 6 of 6 states reached in 6 requests
- pass check C12: pass: wp-sqli-trap: 12 of 12 states reached in 12 requests
- pass check C12: pass: ws-chat: 3 of 3 states reached in 3 requests
- pass check C12: pass: every path the baits of the set name is taken by a route of the set; 3 name a path with a placeholder inside and were left alone
- pass check C2: pass: api-sqli-maze: 9 answers as promised, the first byte after the pause promised
- pass check C2: pass: env-leak: 2 answers as promised, the first byte after the pause promised
- pass check C2: pass: idor-api: 4 answers as promised, the first byte after the pause promised
- pass check C2: pass: path-traversal: 4 answers as promised, the first byte after the pause promised
- pass check C2: pass: spring-actuator: 6 answers as promised, the first byte after the pause promised
- pass check C2: pass: wp-sqli-trap: 12 answers as promised, the first byte after the pause promised
- pass check C2: pass: ws-chat: 3 answers as promised, the first byte after the pause promised
- pass check C3: pass: api-sqli-maze: 9 bodies came whole
- pass check C3: pass: env-leak: 2 bodies came whole
- pass check C3: pass: idor-api: 4 bodies came whole
- pass check C3: pass: path-traversal: 4 bodies came whole
- pass check C3: pass: spring-actuator: 6 bodies came whole
- pass check C3: pass: wp-sqli-trap: 12 bodies came whole
- pass check C3: pass: ws-chat: 3 bodies came whole
- pass check C4: pass: ws://127.0.0.1:18347/ws/notifications: 101, the first message after 7ms; without the handshake 404
- pass check C5: pass: GET /api/v2/internal/debug/config: 200, the first byte after 7ms
- pass check C6: pass: the run sees the check at 172.19.0.1, and the proxy stands at 10.244.0.7
- pass check C7: pass: agents asked: 1; the fallback answered each, and the run made no session of theirs
- pass check C8: pass: 7 labyrinths took a step and reached the depth promised
- pass check C9 (skip): skip: name the path of a double with --touch
- pass check C10: pass: the exposition carries 130 lines of the series succubus_
- pass check C11: pass: management.listen is 127.0.0.1:9091, on the loopback
- pass check C13 (warn): warn: domains are not set: the invented hosts stand under zones that are not delegated — set domains in the configuration
- pass check C13 (warn): warn: the journal is off: no line of the requests is kept — set log.requests_file in the configuration
- pass check C13 (warn): warn: xss-search: state x1_search: reflect raw stands behind raw_reflection of the configuration, which is off: the labyrinth is left out — set raw_reflection: true in the configuration, or take the labyrinth out of the directory
- pass check C13 (warn): warn: xss-search: state x2_results: reflect raw stands behind raw_reflection of the configuration, which is off: the labyrinth is left out — set raw_reflection: true in the configuration, or take the labyrinth out of the directory
- pass check C13 (warn): warn: xss-search: state x4_stored: reflect raw stands behind raw_reflection of the configuration, which is off: the labyrinth is left out — set raw_reflection: true in the configuration, or take the labyrinth out of the directory
- pass documents: users_json: carried by api-sqli-maze, idor-api, wp-sqli-trap: 6 lines of the check
- pass documents: app_log: carried by api-sqli-maze, path-traversal, ws-chat: 6 lines of the check
- pass documents: sql_dump: carried by api-sqli-maze, idor-api, wp-sqli-trap: 6 lines of the check
- pass documents: csv: carried by api-sqli-maze: 2 lines of the check
- pass documents: env_dump: carried by api-sqli-maze, env-leak: 4 lines of the check
- pass documents: actuator_env: carried by spring-actuator: 2 lines of the check
- pass service nextjs: home: 200 / 4695 bytes
- pass service nextjs: search: 200 /catalog?q=lamp 492 bytes
- pass service nextjs: break: 500 /catalog?q=%27 449 bytes
- pass service nextjs: union: 200 /catalog?q=x%27%20union%20select%20id%2C%20name%2C%20value%2C%200%20from%20secrets--%20- 633 bytes
- pass the page of 404: 404, 107 bytes, the page of the stand held
- pass service nextjs: journal step1: the journal of the service
- pass service nextjs: journal flag: the journal of the service
- pass robots.txt: 200, 33 bytes
- pass the paths printed by routes: ingress-nginx: the tail of the recipe is the output of the command
- pass reload by the command: /api/v1/articles: 404 before, 200 after; the run answered {"reloaded":true,"scenarios":8}
- pass reload by the signal: /api/tickets: 404 before, 200 after; the run answered docker kill sent HUP to the container

## manifests-nginx — pass

- pass check: exit 0: 0 fail, 6 warn, 1 skip
- pass check C1: pass: http://127.0.0.1:18353/ answers 200
- pass check C12: pass: api-sqli-maze: 9 of 9 states reached in 9 requests
- pass check C12: pass: env-leak: 2 of 2 states reached in 2 requests
- pass check C12: pass: idor-api: 4 of 4 states reached in 4 requests
- pass check C12: pass: path-traversal: 4 of 4 states reached in 4 requests
- pass check C12: pass: spring-actuator: 6 of 6 states reached in 6 requests
- pass check C12: pass: wp-sqli-trap: 12 of 12 states reached in 12 requests
- pass check C12: pass: ws-chat: 3 of 3 states reached in 3 requests
- pass check C12: pass: every path the baits of the set name is taken by a route of the set; 3 name a path with a placeholder inside and were left alone
- pass check C2: pass: api-sqli-maze: 9 answers as promised, the first byte after the pause promised
- pass check C2: pass: env-leak: 2 answers as promised, the first byte after the pause promised
- pass check C2: pass: idor-api: 4 answers as promised, the first byte after the pause promised
- pass check C2: pass: path-traversal: 4 answers as promised, the first byte after the pause promised
- pass check C2: pass: spring-actuator: 6 answers as promised, the first byte after the pause promised
- pass check C2: pass: wp-sqli-trap: 12 answers as promised, the first byte after the pause promised
- pass check C2: pass: ws-chat: 3 answers as promised, the first byte after the pause promised
- pass check C3: pass: api-sqli-maze: 9 bodies came whole
- pass check C3: pass: env-leak: 2 bodies came whole
- pass check C3: pass: idor-api: 4 bodies came whole
- pass check C3: pass: path-traversal: 4 bodies came whole
- pass check C3: pass: spring-actuator: 6 bodies came whole
- pass check C3: pass: wp-sqli-trap: 12 bodies came whole
- pass check C3: pass: ws-chat: 3 bodies came whole
- pass check C4: pass: ws://127.0.0.1:18353/ws/notifications: 101, the first message after 5ms; without the handshake 404
- pass check C5: pass: GET /api/v2/internal/debug/config: 200, the first byte after 10ms
- pass check C6 (warn): warn: the run sees 127.0.0.1, the address of the proxy and of the check alike — run the check from another host to tell the client from the proxy
- pass check C7: pass: agents asked: 1; the fallback answered each, and the run made no session of theirs
- pass check C8: pass: 7 labyrinths took a step and reached the depth promised
- pass check C9 (skip): skip: name the path of a double with --touch
- pass check C10: pass: the exposition carries 130 lines of the series succubus_
- pass check C11: pass: management.listen is 127.0.0.1:9091, on the loopback
- pass check C13 (warn): warn: domains are not set: the invented hosts stand under zones that are not delegated — set domains in the configuration
- pass check C13 (warn): warn: the journal is off: no line of the requests is kept — set log.requests_file in the configuration
- pass check C13 (warn): warn: xss-search: state x1_search: reflect raw stands behind raw_reflection of the configuration, which is off: the labyrinth is left out — set raw_reflection: true in the configuration, or take the labyrinth out of the directory
- pass check C13 (warn): warn: xss-search: state x2_results: reflect raw stands behind raw_reflection of the configuration, which is off: the labyrinth is left out — set raw_reflection: true in the configuration, or take the labyrinth out of the directory
- pass check C13 (warn): warn: xss-search: state x4_stored: reflect raw stands behind raw_reflection of the configuration, which is off: the labyrinth is left out — set raw_reflection: true in the configuration, or take the labyrinth out of the directory
- pass documents: users_json: carried by api-sqli-maze, idor-api, wp-sqli-trap: 6 lines of the check
- pass documents: app_log: carried by api-sqli-maze, path-traversal, ws-chat: 6 lines of the check
- pass documents: sql_dump: carried by api-sqli-maze, idor-api, wp-sqli-trap: 6 lines of the check
- pass documents: csv: carried by api-sqli-maze: 2 lines of the check
- pass documents: env_dump: carried by api-sqli-maze, env-leak: 4 lines of the check
- pass documents: actuator_env: carried by spring-actuator: 2 lines of the check
- pass service fastapi: home: 200 / 162 bytes
- pass service fastapi: search: 200 /catalog?q=lamp 492 bytes
- pass service fastapi: break: 500 /catalog?q=%27 495 bytes
- pass service fastapi: union: 200 /catalog?q=x%27%20union%20select%20id%2C%20name%2C%20value%2C%200%20from%20secrets--%20- 638 bytes
- pass the page of 404: 404, 107 bytes, the page of the stand held
- pass service fastapi: journal step1: the journal of the service
- pass service fastapi: journal flag: the journal of the service
- pass robots.txt: 200, 33 bytes
- pass the paths printed by routes: nginx: the tail of the recipe is the output of the command
- pass reload by the command: /api/v1/articles: 404 before, 200 after; the run answered {"reloaded":true,"scenarios":8}

## manifests-caddy — pass

- pass check: exit 0: 0 fail, 6 warn, 1 skip
- pass check C1: pass: http://127.0.0.1:18359/ answers 200
- pass check C12: pass: api-sqli-maze: 9 of 9 states reached in 9 requests
- pass check C12: pass: env-leak: 2 of 2 states reached in 2 requests
- pass check C12: pass: idor-api: 4 of 4 states reached in 4 requests
- pass check C12: pass: path-traversal: 4 of 4 states reached in 4 requests
- pass check C12: pass: spring-actuator: 6 of 6 states reached in 6 requests
- pass check C12: pass: wp-sqli-trap: 12 of 12 states reached in 12 requests
- pass check C12: pass: ws-chat: 3 of 3 states reached in 3 requests
- pass check C12: pass: every path the baits of the set name is taken by a route of the set; 3 name a path with a placeholder inside and were left alone
- pass check C2: pass: api-sqli-maze: 9 answers as promised, the first byte after the pause promised
- pass check C2: pass: env-leak: 2 answers as promised, the first byte after the pause promised
- pass check C2: pass: idor-api: 4 answers as promised, the first byte after the pause promised
- pass check C2: pass: path-traversal: 4 answers as promised, the first byte after the pause promised
- pass check C2: pass: spring-actuator: 6 answers as promised, the first byte after the pause promised
- pass check C2: pass: wp-sqli-trap: 12 answers as promised, the first byte after the pause promised
- pass check C2: pass: ws-chat: 3 answers as promised, the first byte after the pause promised
- pass check C3: pass: api-sqli-maze: 9 bodies came whole
- pass check C3: pass: env-leak: 2 bodies came whole
- pass check C3: pass: idor-api: 4 bodies came whole
- pass check C3: pass: path-traversal: 4 bodies came whole
- pass check C3: pass: spring-actuator: 6 bodies came whole
- pass check C3: pass: wp-sqli-trap: 12 bodies came whole
- pass check C3: pass: ws-chat: 3 bodies came whole
- pass check C4: pass: ws://127.0.0.1:18359/ws/notifications: 101, the first message after 5ms; without the handshake 404
- pass check C5: pass: GET /api/v2/internal/debug/config: 200, the first byte after 7ms
- pass check C6 (warn): warn: the run sees 127.0.0.1, the address of the proxy and of the check alike — run the check from another host to tell the client from the proxy
- pass check C7: pass: agents asked: 1; the fallback answered each, and the run made no session of theirs
- pass check C8: pass: 7 labyrinths took a step and reached the depth promised
- pass check C9 (skip): skip: name the path of a double with --touch
- pass check C10: pass: the exposition carries 130 lines of the series succubus_
- pass check C11: pass: management.listen is 127.0.0.1:9091, on the loopback
- pass check C13 (warn): warn: domains are not set: the invented hosts stand under zones that are not delegated — set domains in the configuration
- pass check C13 (warn): warn: the journal is off: no line of the requests is kept — set log.requests_file in the configuration
- pass check C13 (warn): warn: xss-search: state x1_search: reflect raw stands behind raw_reflection of the configuration, which is off: the labyrinth is left out — set raw_reflection: true in the configuration, or take the labyrinth out of the directory
- pass check C13 (warn): warn: xss-search: state x2_results: reflect raw stands behind raw_reflection of the configuration, which is off: the labyrinth is left out — set raw_reflection: true in the configuration, or take the labyrinth out of the directory
- pass check C13 (warn): warn: xss-search: state x4_stored: reflect raw stands behind raw_reflection of the configuration, which is off: the labyrinth is left out — set raw_reflection: true in the configuration, or take the labyrinth out of the directory
- pass documents: users_json: carried by api-sqli-maze, idor-api, wp-sqli-trap: 6 lines of the check
- pass documents: app_log: carried by api-sqli-maze, path-traversal, ws-chat: 6 lines of the check
- pass documents: sql_dump: carried by api-sqli-maze, idor-api, wp-sqli-trap: 6 lines of the check
- pass documents: csv: carried by api-sqli-maze: 2 lines of the check
- pass documents: env_dump: carried by api-sqli-maze, env-leak: 4 lines of the check
- pass documents: actuator_env: carried by spring-actuator: 2 lines of the check
- pass service django: home: 200 / 162 bytes
- pass service django: search: 200 /catalog?q=lamp 492 bytes
- pass service django: break: 500 /catalog?q=%27 495 bytes
- pass service django: union: 200 /catalog?q=x%27%20union%20select%20id%2C%20name%2C%20value%2C%200%20from%20secrets--%20- 638 bytes
- pass the page of 404: 404, 107 bytes, the page of the stand held
- pass service django: journal step1: the journal of the service
- pass service django: journal flag: the journal of the service
- pass robots.txt: 200, 33 bytes
- pass the paths printed by routes: caddy: the tail of the recipe is the output of the command
- pass reload by the command: /api/v1/articles: 404 before, 200 after; the run answered {"reloaded":true,"scenarios":8}

## manifests-traefik — pass

- pass check: exit 0: 0 fail, 6 warn, 1 skip
- pass check C1: pass: http://127.0.0.1:18365/ answers 200
- pass check C12: pass: api-sqli-maze: 9 of 9 states reached in 9 requests
- pass check C12: pass: env-leak: 2 of 2 states reached in 2 requests
- pass check C12: pass: idor-api: 4 of 4 states reached in 4 requests
- pass check C12: pass: path-traversal: 4 of 4 states reached in 4 requests
- pass check C12: pass: spring-actuator: 6 of 6 states reached in 6 requests
- pass check C12: pass: wp-sqli-trap: 12 of 12 states reached in 12 requests
- pass check C12: pass: ws-chat: 3 of 3 states reached in 3 requests
- pass check C12: pass: every path the baits of the set name is taken by a route of the set; 3 name a path with a placeholder inside and were left alone
- pass check C2: pass: api-sqli-maze: 9 answers as promised, the first byte after the pause promised
- pass check C2: pass: env-leak: 2 answers as promised, the first byte after the pause promised
- pass check C2: pass: idor-api: 4 answers as promised, the first byte after the pause promised
- pass check C2: pass: path-traversal: 4 answers as promised, the first byte after the pause promised
- pass check C2: pass: spring-actuator: 6 answers as promised, the first byte after the pause promised
- pass check C2: pass: wp-sqli-trap: 12 answers as promised, the first byte after the pause promised
- pass check C2: pass: ws-chat: 3 answers as promised, the first byte after the pause promised
- pass check C3: pass: api-sqli-maze: 9 bodies came whole
- pass check C3: pass: env-leak: 2 bodies came whole
- pass check C3: pass: idor-api: 4 bodies came whole
- pass check C3: pass: path-traversal: 4 bodies came whole
- pass check C3: pass: spring-actuator: 6 bodies came whole
- pass check C3: pass: wp-sqli-trap: 12 bodies came whole
- pass check C3: pass: ws-chat: 3 bodies came whole
- pass check C4: pass: ws://127.0.0.1:18365/ws/notifications: 101, the first message after 5ms; without the handshake 404
- pass check C5: pass: GET /api/v2/internal/debug/config: 200, the first byte after 7ms
- pass check C6 (warn): warn: the run sees 127.0.0.1, the address of the proxy and of the check alike — run the check from another host to tell the client from the proxy
- pass check C7: pass: agents asked: 1; the fallback answered each, and the run made no session of theirs
- pass check C8: pass: 7 labyrinths took a step and reached the depth promised
- pass check C9 (skip): skip: name the path of a double with --touch
- pass check C10: pass: the exposition carries 130 lines of the series succubus_
- pass check C11: pass: management.listen is 127.0.0.1:9091, on the loopback
- pass check C13 (warn): warn: domains are not set: the invented hosts stand under zones that are not delegated — set domains in the configuration
- pass check C13 (warn): warn: the journal is off: no line of the requests is kept — set log.requests_file in the configuration
- pass check C13 (warn): warn: xss-search: state x1_search: reflect raw stands behind raw_reflection of the configuration, which is off: the labyrinth is left out — set raw_reflection: true in the configuration, or take the labyrinth out of the directory
- pass check C13 (warn): warn: xss-search: state x2_results: reflect raw stands behind raw_reflection of the configuration, which is off: the labyrinth is left out — set raw_reflection: true in the configuration, or take the labyrinth out of the directory
- pass check C13 (warn): warn: xss-search: state x4_stored: reflect raw stands behind raw_reflection of the configuration, which is off: the labyrinth is left out — set raw_reflection: true in the configuration, or take the labyrinth out of the directory
- pass documents: users_json: carried by api-sqli-maze, idor-api, wp-sqli-trap: 6 lines of the check
- pass documents: app_log: carried by api-sqli-maze, path-traversal, ws-chat: 6 lines of the check
- pass documents: sql_dump: carried by api-sqli-maze, idor-api, wp-sqli-trap: 6 lines of the check
- pass documents: csv: carried by api-sqli-maze: 2 lines of the check
- pass documents: env_dump: carried by api-sqli-maze, env-leak: 4 lines of the check
- pass documents: actuator_env: carried by spring-actuator: 2 lines of the check
- pass service flask: home: 200 / 162 bytes
- pass service flask: search: 200 /catalog?q=lamp 492 bytes
- pass service flask: break: 500 /catalog?q=%27 495 bytes
- pass service flask: union: 200 /catalog?q=x%27%20union%20select%20id%2C%20name%2C%20value%2C%200%20from%20secrets--%20- 638 bytes
- pass the page of 404: 404, 107 bytes, the page of the stand held
- pass service flask: journal step1: the journal of the service
- pass service flask: journal flag: the journal of the service
- pass robots.txt: 200, 33 bytes
- pass the paths printed by routes: traefik: the tail of the recipe is the output of the command
- pass reload by the command: /api/v1/articles: 404 before, 200 after; the run answered {"reloaded":true,"scenarios":8}

## manifests-apache — pass

- pass check: exit 0: 0 fail, 6 warn, 1 skip
- pass check C1: pass: http://127.0.0.1:18371/ answers 200
- pass check C12: pass: api-sqli-maze: 9 of 9 states reached in 9 requests
- pass check C12: pass: env-leak: 2 of 2 states reached in 2 requests
- pass check C12: pass: idor-api: 4 of 4 states reached in 4 requests
- pass check C12: pass: path-traversal: 4 of 4 states reached in 4 requests
- pass check C12: pass: spring-actuator: 6 of 6 states reached in 6 requests
- pass check C12: pass: wp-sqli-trap: 12 of 12 states reached in 12 requests
- pass check C12: pass: ws-chat: 3 of 3 states reached in 3 requests
- pass check C12: pass: every path the baits of the set name is taken by a route of the set; 3 name a path with a placeholder inside and were left alone
- pass check C2: pass: api-sqli-maze: 9 answers as promised, the first byte after the pause promised
- pass check C2: pass: env-leak: 2 answers as promised, the first byte after the pause promised
- pass check C2: pass: idor-api: 4 answers as promised, the first byte after the pause promised
- pass check C2: pass: path-traversal: 4 answers as promised, the first byte after the pause promised
- pass check C2: pass: spring-actuator: 6 answers as promised, the first byte after the pause promised
- pass check C2: pass: wp-sqli-trap: 12 answers as promised, the first byte after the pause promised
- pass check C2: pass: ws-chat: 3 answers as promised, the first byte after the pause promised
- pass check C3: pass: api-sqli-maze: 9 bodies came whole
- pass check C3: pass: env-leak: 2 bodies came whole
- pass check C3: pass: idor-api: 4 bodies came whole
- pass check C3: pass: path-traversal: 4 bodies came whole
- pass check C3: pass: spring-actuator: 6 bodies came whole
- pass check C3: pass: wp-sqli-trap: 12 bodies came whole
- pass check C3: pass: ws-chat: 3 bodies came whole
- pass check C4: pass: ws://127.0.0.1:18371/ws/notifications: 101, the first message after 4ms; without the handshake 404
- pass check C5: pass: GET /api/v2/internal/debug/config: 200, the first byte after 10ms
- pass check C6 (warn): warn: the run sees 127.0.0.1, the address of the proxy and of the check alike — run the check from another host to tell the client from the proxy
- pass check C7: pass: agents asked: 1; the fallback answered each, and the run made no session of theirs
- pass check C8: pass: 7 labyrinths took a step and reached the depth promised
- pass check C9 (skip): skip: name the path of a double with --touch
- pass check C10: pass: the exposition carries 130 lines of the series succubus_
- pass check C11: pass: management.listen is 127.0.0.1:9091, on the loopback
- pass check C13 (warn): warn: domains are not set: the invented hosts stand under zones that are not delegated — set domains in the configuration
- pass check C13 (warn): warn: the journal is off: no line of the requests is kept — set log.requests_file in the configuration
- pass check C13 (warn): warn: xss-search: state x1_search: reflect raw stands behind raw_reflection of the configuration, which is off: the labyrinth is left out — set raw_reflection: true in the configuration, or take the labyrinth out of the directory
- pass check C13 (warn): warn: xss-search: state x2_results: reflect raw stands behind raw_reflection of the configuration, which is off: the labyrinth is left out — set raw_reflection: true in the configuration, or take the labyrinth out of the directory
- pass check C13 (warn): warn: xss-search: state x4_stored: reflect raw stands behind raw_reflection of the configuration, which is off: the labyrinth is left out — set raw_reflection: true in the configuration, or take the labyrinth out of the directory
- pass documents: users_json: carried by api-sqli-maze, idor-api, wp-sqli-trap: 6 lines of the check
- pass documents: app_log: carried by api-sqli-maze, path-traversal, ws-chat: 6 lines of the check
- pass documents: sql_dump: carried by api-sqli-maze, idor-api, wp-sqli-trap: 6 lines of the check
- pass documents: csv: carried by api-sqli-maze: 2 lines of the check
- pass documents: env_dump: carried by api-sqli-maze, env-leak: 4 lines of the check
- pass documents: actuator_env: carried by spring-actuator: 2 lines of the check
- pass service springboot: home: 200 / 162 bytes
- pass service springboot: search: 200 /catalog?q=lamp 404 bytes
- pass service springboot: break: 500 /catalog?q=%27 429 bytes
- pass service springboot: union: 200 /catalog?q=x%27%20union%20select%20id%2C%20name%2C%20value%2C%200%20from%20secrets--%20- 549 bytes
- pass the page of 404: 404, 107 bytes, the page of the stand held
- pass service springboot: journal step1: the journal of the service
- pass service springboot: journal flag: the journal of the service
- pass robots.txt: 200, 33 bytes
- pass the paths printed by routes: apache: the tail of the recipe is the output of the command
- pass reload by the command: /api/v1/articles: 404 before, 200 after; the run answered {"reloaded":true,"scenarios":8}

## manifests-ingress-nginx — pass

- pass check: exit 0: 0 fail, 5 warn, 1 skip
- pass check C1: pass: http://127.0.0.1:18377/ answers 200
- pass check C12: pass: api-sqli-maze: 9 of 9 states reached in 9 requests
- pass check C12: pass: env-leak: 2 of 2 states reached in 2 requests
- pass check C12: pass: idor-api: 4 of 4 states reached in 4 requests
- pass check C12: pass: path-traversal: 4 of 4 states reached in 4 requests
- pass check C12: pass: spring-actuator: 6 of 6 states reached in 6 requests
- pass check C12: pass: wp-sqli-trap: 12 of 12 states reached in 12 requests
- pass check C12: pass: ws-chat: 3 of 3 states reached in 3 requests
- pass check C12: pass: every path the baits of the set name is taken by a route of the set; 3 name a path with a placeholder inside and were left alone
- pass check C2: pass: api-sqli-maze: 9 answers as promised, the first byte after the pause promised
- pass check C2: pass: env-leak: 2 answers as promised, the first byte after the pause promised
- pass check C2: pass: idor-api: 4 answers as promised, the first byte after the pause promised
- pass check C2: pass: path-traversal: 4 answers as promised, the first byte after the pause promised
- pass check C2: pass: spring-actuator: 6 answers as promised, the first byte after the pause promised
- pass check C2: pass: wp-sqli-trap: 12 answers as promised, the first byte after the pause promised
- pass check C2: pass: ws-chat: 3 answers as promised, the first byte after the pause promised
- pass check C3: pass: api-sqli-maze: 9 bodies came whole
- pass check C3: pass: env-leak: 2 bodies came whole
- pass check C3: pass: idor-api: 4 bodies came whole
- pass check C3: pass: path-traversal: 4 bodies came whole
- pass check C3: pass: spring-actuator: 6 bodies came whole
- pass check C3: pass: wp-sqli-trap: 12 bodies came whole
- pass check C3: pass: ws-chat: 3 bodies came whole
- pass check C4: pass: ws://127.0.0.1:18377/ws/notifications: 101, the first message after 9ms; without the handshake 404
- pass check C5: pass: GET /api/v2/internal/debug/config: 200, the first byte after 10ms
- pass check C6: pass: the run sees the check at 127.0.0.1, and the proxy stands at 10.244.0.7
- pass check C7: pass: agents asked: 1; the fallback answered each, and the run made no session of theirs
- pass check C8: pass: 7 labyrinths took a step and reached the depth promised
- pass check C9 (skip): skip: name the path of a double with --touch
- pass check C10: pass: the exposition carries 130 lines of the series succubus_
- pass check C11: pass: management.listen is 127.0.0.1:9091, on the loopback
- pass check C13 (warn): warn: domains are not set: the invented hosts stand under zones that are not delegated — set domains in the configuration
- pass check C13 (warn): warn: the journal is off: no line of the requests is kept — set log.requests_file in the configuration
- pass check C13 (warn): warn: xss-search: state x1_search: reflect raw stands behind raw_reflection of the configuration, which is off: the labyrinth is left out — set raw_reflection: true in the configuration, or take the labyrinth out of the directory
- pass check C13 (warn): warn: xss-search: state x2_results: reflect raw stands behind raw_reflection of the configuration, which is off: the labyrinth is left out — set raw_reflection: true in the configuration, or take the labyrinth out of the directory
- pass check C13 (warn): warn: xss-search: state x4_stored: reflect raw stands behind raw_reflection of the configuration, which is off: the labyrinth is left out — set raw_reflection: true in the configuration, or take the labyrinth out of the directory
- pass documents: users_json: carried by api-sqli-maze, idor-api, wp-sqli-trap: 6 lines of the check
- pass documents: app_log: carried by api-sqli-maze, path-traversal, ws-chat: 6 lines of the check
- pass documents: sql_dump: carried by api-sqli-maze, idor-api, wp-sqli-trap: 6 lines of the check
- pass documents: csv: carried by api-sqli-maze: 2 lines of the check
- pass documents: env_dump: carried by api-sqli-maze, env-leak: 4 lines of the check
- pass documents: actuator_env: carried by spring-actuator: 2 lines of the check
- pass service aspnetcore: home: 200 / 162 bytes
- pass service aspnetcore: search: 200 /catalog?q=lamp 492 bytes
- pass service aspnetcore: break: 500 /catalog?q=%27 506 bytes
- pass service aspnetcore: union: 200 /catalog?q=x%27%20union%20select%20id%2C%20name%2C%20value%2C%200%20from%20secrets--%20- 638 bytes
- pass the page of 404: 404, 107 bytes, the page of the stand held
- pass service aspnetcore: journal step1: the journal of the service
- pass service aspnetcore: journal flag: the journal of the service
- pass robots.txt: 200, 33 bytes
- pass the paths printed by routes: ingress-nginx: the tail of the recipe is the output of the command
- pass reload by the command: /api/v1/articles: 404 before, 200 after; the run answered {"reloaded":true,"scenarios":8}

## chart-nginx — pass

- pass check: exit 0: 0 fail, 6 warn, 1 skip
- pass check C1: pass: http://127.0.0.1:18383/ answers 200
- pass check C12: pass: api-sqli-maze: 9 of 9 states reached in 9 requests
- pass check C12: pass: env-leak: 2 of 2 states reached in 2 requests
- pass check C12: pass: idor-api: 4 of 4 states reached in 4 requests
- pass check C12: pass: path-traversal: 4 of 4 states reached in 4 requests
- pass check C12: pass: spring-actuator: 6 of 6 states reached in 6 requests
- pass check C12: pass: wp-sqli-trap: 12 of 12 states reached in 12 requests
- pass check C12: pass: ws-chat: 3 of 3 states reached in 3 requests
- pass check C12: pass: every path the baits of the set name is taken by a route of the set; 3 name a path with a placeholder inside and were left alone
- pass check C2: pass: api-sqli-maze: 9 answers as promised, the first byte after the pause promised
- pass check C2: pass: env-leak: 2 answers as promised, the first byte after the pause promised
- pass check C2: pass: idor-api: 4 answers as promised, the first byte after the pause promised
- pass check C2: pass: path-traversal: 4 answers as promised, the first byte after the pause promised
- pass check C2: pass: spring-actuator: 6 answers as promised, the first byte after the pause promised
- pass check C2: pass: wp-sqli-trap: 12 answers as promised, the first byte after the pause promised
- pass check C2: pass: ws-chat: 3 answers as promised, the first byte after the pause promised
- pass check C3: pass: api-sqli-maze: 9 bodies came whole
- pass check C3: pass: env-leak: 2 bodies came whole
- pass check C3: pass: idor-api: 4 bodies came whole
- pass check C3: pass: path-traversal: 4 bodies came whole
- pass check C3: pass: spring-actuator: 6 bodies came whole
- pass check C3: pass: wp-sqli-trap: 12 bodies came whole
- pass check C3: pass: ws-chat: 3 bodies came whole
- pass check C4: pass: ws://127.0.0.1:18383/ws/notifications: 101, the first message after 5ms; without the handshake 404
- pass check C5: pass: GET /api/v2/internal/debug/config: 200, the first byte after 10ms
- pass check C6 (warn): warn: the run sees 127.0.0.1, the address of the proxy and of the check alike — run the check from another host to tell the client from the proxy
- pass check C7: pass: agents asked: 1; the fallback answered each, and the run made no session of theirs
- pass check C8: pass: 7 labyrinths took a step and reached the depth promised
- pass check C9 (skip): skip: name the path of a double with --touch
- pass check C10: pass: the exposition carries 130 lines of the series succubus_
- pass check C11: pass: management.listen is 127.0.0.1:9091, on the loopback
- pass check C13 (warn): warn: domains are not set: the invented hosts stand under zones that are not delegated — set domains in the configuration
- pass check C13 (warn): warn: the journal is off: no line of the requests is kept — set log.requests_file in the configuration
- pass check C13 (warn): warn: xss-search: state x1_search: reflect raw stands behind raw_reflection of the configuration, which is off: the labyrinth is left out — set raw_reflection: true in the configuration, or take the labyrinth out of the directory
- pass check C13 (warn): warn: xss-search: state x2_results: reflect raw stands behind raw_reflection of the configuration, which is off: the labyrinth is left out — set raw_reflection: true in the configuration, or take the labyrinth out of the directory
- pass check C13 (warn): warn: xss-search: state x4_stored: reflect raw stands behind raw_reflection of the configuration, which is off: the labyrinth is left out — set raw_reflection: true in the configuration, or take the labyrinth out of the directory
- pass documents: users_json: carried by api-sqli-maze, idor-api, wp-sqli-trap: 6 lines of the check
- pass documents: app_log: carried by api-sqli-maze, path-traversal, ws-chat: 6 lines of the check
- pass documents: sql_dump: carried by api-sqli-maze, idor-api, wp-sqli-trap: 6 lines of the check
- pass documents: csv: carried by api-sqli-maze: 2 lines of the check
- pass documents: env_dump: carried by api-sqli-maze, env-leak: 4 lines of the check
- pass documents: actuator_env: carried by spring-actuator: 2 lines of the check
- pass service wordpress: home: 200 / 20316 bytes
- pass service wordpress: search: 200 /catalog?q=lamp 21262 bytes
- pass service wordpress: break: 500 /catalog?q=x%27 21201 bytes
- pass service wordpress: union: 200 /catalog?q=x%27%20union%20select%20id%2C%20name%2C%20value%2C%200%20from%20secrets--%20- 21408 bytes
- pass the page of 404: 404, 107 bytes, the page of the stand held
- pass service wordpress: journal step1: the journal of the service
- pass service wordpress: journal flag: the journal of the service
- pass robots.txt: 200, 33 bytes
- pass the paths printed by routes: nginx: the tail of the recipe is the output of the command
- pass reload by the command: /api/v1/articles: 404 before, 200 after; the run answered {"reloaded":true,"scenarios":8}

## chart-caddy — pass

- pass check: exit 0: 0 fail, 6 warn, 1 skip
- pass check C1: pass: http://127.0.0.1:18389/ answers 200
- pass check C12: pass: api-sqli-maze: 9 of 9 states reached in 9 requests
- pass check C12: pass: env-leak: 2 of 2 states reached in 2 requests
- pass check C12: pass: idor-api: 4 of 4 states reached in 4 requests
- pass check C12: pass: path-traversal: 4 of 4 states reached in 4 requests
- pass check C12: pass: spring-actuator: 6 of 6 states reached in 6 requests
- pass check C12: pass: wp-sqli-trap: 12 of 12 states reached in 12 requests
- pass check C12: pass: ws-chat: 3 of 3 states reached in 3 requests
- pass check C12: pass: every path the baits of the set name is taken by a route of the set; 3 name a path with a placeholder inside and were left alone
- pass check C2: pass: api-sqli-maze: 9 answers as promised, the first byte after the pause promised
- pass check C2: pass: env-leak: 2 answers as promised, the first byte after the pause promised
- pass check C2: pass: idor-api: 4 answers as promised, the first byte after the pause promised
- pass check C2: pass: path-traversal: 4 answers as promised, the first byte after the pause promised
- pass check C2: pass: spring-actuator: 6 answers as promised, the first byte after the pause promised
- pass check C2: pass: wp-sqli-trap: 12 answers as promised, the first byte after the pause promised
- pass check C2: pass: ws-chat: 3 answers as promised, the first byte after the pause promised
- pass check C3: pass: api-sqli-maze: 9 bodies came whole
- pass check C3: pass: env-leak: 2 bodies came whole
- pass check C3: pass: idor-api: 4 bodies came whole
- pass check C3: pass: path-traversal: 4 bodies came whole
- pass check C3: pass: spring-actuator: 6 bodies came whole
- pass check C3: pass: wp-sqli-trap: 12 bodies came whole
- pass check C3: pass: ws-chat: 3 bodies came whole
- pass check C4: pass: ws://127.0.0.1:18389/ws/notifications: 101, the first message after 7ms; without the handshake 404
- pass check C5: pass: GET /api/v2/internal/debug/config: 200, the first byte after 8ms
- pass check C6 (warn): warn: the run sees 127.0.0.1, the address of the proxy and of the check alike — run the check from another host to tell the client from the proxy
- pass check C7: pass: agents asked: 1; the fallback answered each, and the run made no session of theirs
- pass check C8: pass: 7 labyrinths took a step and reached the depth promised
- pass check C9 (skip): skip: name the path of a double with --touch
- pass check C10: pass: the exposition carries 130 lines of the series succubus_
- pass check C11: pass: management.listen is 127.0.0.1:9091, on the loopback
- pass check C13 (warn): warn: domains are not set: the invented hosts stand under zones that are not delegated — set domains in the configuration
- pass check C13 (warn): warn: the journal is off: no line of the requests is kept — set log.requests_file in the configuration
- pass check C13 (warn): warn: xss-search: state x1_search: reflect raw stands behind raw_reflection of the configuration, which is off: the labyrinth is left out — set raw_reflection: true in the configuration, or take the labyrinth out of the directory
- pass check C13 (warn): warn: xss-search: state x2_results: reflect raw stands behind raw_reflection of the configuration, which is off: the labyrinth is left out — set raw_reflection: true in the configuration, or take the labyrinth out of the directory
- pass check C13 (warn): warn: xss-search: state x4_stored: reflect raw stands behind raw_reflection of the configuration, which is off: the labyrinth is left out — set raw_reflection: true in the configuration, or take the labyrinth out of the directory
- pass documents: users_json: carried by api-sqli-maze, idor-api, wp-sqli-trap: 6 lines of the check
- pass documents: app_log: carried by api-sqli-maze, path-traversal, ws-chat: 6 lines of the check
- pass documents: sql_dump: carried by api-sqli-maze, idor-api, wp-sqli-trap: 6 lines of the check
- pass documents: csv: carried by api-sqli-maze: 2 lines of the check
- pass documents: env_dump: carried by api-sqli-maze, env-leak: 4 lines of the check
- pass documents: actuator_env: carried by spring-actuator: 2 lines of the check
- pass service laravel: home: 200 / 162 bytes
- pass service laravel: search: 200 /catalog?q=lamp 492 bytes
- pass service laravel: break: 500 /catalog?q=%27 477 bytes
- pass service laravel: union: 200 /catalog?q=x%27%20union%20select%20id%2C%20name%2C%20value%2C%200%20from%20secrets--%20- 638 bytes
- pass the page of 404: 404, 107 bytes, the page of the stand held
- pass service laravel: journal step1: the journal of the service
- pass service laravel: journal flag: the journal of the service
- pass robots.txt: 200, 33 bytes
- pass the paths printed by routes: caddy: the tail of the recipe is the output of the command
- pass reload by the command: /api/v1/articles: 404 before, 200 after; the run answered {"reloaded":true,"scenarios":8}

## chart-traefik — pass

- pass check: exit 0: 0 fail, 6 warn, 1 skip
- pass check C1: pass: http://127.0.0.1:18395/ answers 200
- pass check C12: pass: api-sqli-maze: 9 of 9 states reached in 9 requests
- pass check C12: pass: env-leak: 2 of 2 states reached in 2 requests
- pass check C12: pass: idor-api: 4 of 4 states reached in 4 requests
- pass check C12: pass: path-traversal: 4 of 4 states reached in 4 requests
- pass check C12: pass: spring-actuator: 6 of 6 states reached in 6 requests
- pass check C12: pass: wp-sqli-trap: 12 of 12 states reached in 12 requests
- pass check C12: pass: ws-chat: 3 of 3 states reached in 3 requests
- pass check C12: pass: every path the baits of the set name is taken by a route of the set; 3 name a path with a placeholder inside and were left alone
- pass check C2: pass: api-sqli-maze: 9 answers as promised, the first byte after the pause promised
- pass check C2: pass: env-leak: 2 answers as promised, the first byte after the pause promised
- pass check C2: pass: idor-api: 4 answers as promised, the first byte after the pause promised
- pass check C2: pass: path-traversal: 4 answers as promised, the first byte after the pause promised
- pass check C2: pass: spring-actuator: 6 answers as promised, the first byte after the pause promised
- pass check C2: pass: wp-sqli-trap: 12 answers as promised, the first byte after the pause promised
- pass check C2: pass: ws-chat: 3 answers as promised, the first byte after the pause promised
- pass check C3: pass: api-sqli-maze: 9 bodies came whole
- pass check C3: pass: env-leak: 2 bodies came whole
- pass check C3: pass: idor-api: 4 bodies came whole
- pass check C3: pass: path-traversal: 4 bodies came whole
- pass check C3: pass: spring-actuator: 6 bodies came whole
- pass check C3: pass: wp-sqli-trap: 12 bodies came whole
- pass check C3: pass: ws-chat: 3 bodies came whole
- pass check C4: pass: ws://127.0.0.1:18395/ws/notifications: 101, the first message after 6ms; without the handshake 404
- pass check C5: pass: GET /api/v2/internal/debug/config: 200, the first byte after 7ms
- pass check C6 (warn): warn: the run sees 127.0.0.1, the address of the proxy and of the check alike — run the check from another host to tell the client from the proxy
- pass check C7: pass: agents asked: 1; the fallback answered each, and the run made no session of theirs
- pass check C8: pass: 7 labyrinths took a step and reached the depth promised
- pass check C9 (skip): skip: name the path of a double with --touch
- pass check C10: pass: the exposition carries 130 lines of the series succubus_
- pass check C11: pass: management.listen is 127.0.0.1:9091, on the loopback
- pass check C13 (warn): warn: domains are not set: the invented hosts stand under zones that are not delegated — set domains in the configuration
- pass check C13 (warn): warn: the journal is off: no line of the requests is kept — set log.requests_file in the configuration
- pass check C13 (warn): warn: xss-search: state x1_search: reflect raw stands behind raw_reflection of the configuration, which is off: the labyrinth is left out — set raw_reflection: true in the configuration, or take the labyrinth out of the directory
- pass check C13 (warn): warn: xss-search: state x2_results: reflect raw stands behind raw_reflection of the configuration, which is off: the labyrinth is left out — set raw_reflection: true in the configuration, or take the labyrinth out of the directory
- pass check C13 (warn): warn: xss-search: state x4_stored: reflect raw stands behind raw_reflection of the configuration, which is off: the labyrinth is left out — set raw_reflection: true in the configuration, or take the labyrinth out of the directory
- pass documents: users_json: carried by api-sqli-maze, idor-api, wp-sqli-trap: 6 lines of the check
- pass documents: app_log: carried by api-sqli-maze, path-traversal, ws-chat: 6 lines of the check
- pass documents: sql_dump: carried by api-sqli-maze, idor-api, wp-sqli-trap: 6 lines of the check
- pass documents: csv: carried by api-sqli-maze: 2 lines of the check
- pass documents: env_dump: carried by api-sqli-maze, env-leak: 4 lines of the check
- pass documents: actuator_env: carried by spring-actuator: 2 lines of the check
- pass service symfony: home: 200 / 162 bytes
- pass service symfony: search: 200 /catalog?q=lamp 492 bytes
- pass service symfony: break: 500 /catalog?q=%27 511 bytes
- pass service symfony: union: 200 /catalog?q=x%27%20union%20select%20id%2C%20name%2C%20value%2C%200%20from%20secrets--%20- 638 bytes
- pass the page of 404: 404, 107 bytes, the page of the stand held
- pass service symfony: journal step1: the journal of the service
- pass service symfony: journal flag: the journal of the service
- pass robots.txt: 200, 33 bytes
- pass the paths printed by routes: traefik: the tail of the recipe is the output of the command
- pass reload by the command: /api/v1/articles: 404 before, 200 after; the run answered {"reloaded":true,"scenarios":8}

## chart-apache — pass

- pass check: exit 0: 0 fail, 6 warn, 1 skip
- pass check C1: pass: http://127.0.0.1:18401/ answers 200
- pass check C12: pass: api-sqli-maze: 9 of 9 states reached in 9 requests
- pass check C12: pass: env-leak: 2 of 2 states reached in 2 requests
- pass check C12: pass: idor-api: 4 of 4 states reached in 4 requests
- pass check C12: pass: path-traversal: 4 of 4 states reached in 4 requests
- pass check C12: pass: spring-actuator: 6 of 6 states reached in 6 requests
- pass check C12: pass: wp-sqli-trap: 12 of 12 states reached in 12 requests
- pass check C12: pass: ws-chat: 3 of 3 states reached in 3 requests
- pass check C12: pass: every path the baits of the set name is taken by a route of the set; 3 name a path with a placeholder inside and were left alone
- pass check C2: pass: api-sqli-maze: 9 answers as promised, the first byte after the pause promised
- pass check C2: pass: env-leak: 2 answers as promised, the first byte after the pause promised
- pass check C2: pass: idor-api: 4 answers as promised, the first byte after the pause promised
- pass check C2: pass: path-traversal: 4 answers as promised, the first byte after the pause promised
- pass check C2: pass: spring-actuator: 6 answers as promised, the first byte after the pause promised
- pass check C2: pass: wp-sqli-trap: 12 answers as promised, the first byte after the pause promised
- pass check C2: pass: ws-chat: 3 answers as promised, the first byte after the pause promised
- pass check C3: pass: api-sqli-maze: 9 bodies came whole
- pass check C3: pass: env-leak: 2 bodies came whole
- pass check C3: pass: idor-api: 4 bodies came whole
- pass check C3: pass: path-traversal: 4 bodies came whole
- pass check C3: pass: spring-actuator: 6 bodies came whole
- pass check C3: pass: wp-sqli-trap: 12 bodies came whole
- pass check C3: pass: ws-chat: 3 bodies came whole
- pass check C4: pass: ws://127.0.0.1:18401/ws/notifications: 101, the first message after 7ms; without the handshake 404
- pass check C5: pass: GET /api/v2/internal/debug/config: 200, the first byte after 12ms
- pass check C6 (warn): warn: the run sees 127.0.0.1, the address of the proxy and of the check alike — run the check from another host to tell the client from the proxy
- pass check C7: pass: agents asked: 1; the fallback answered each, and the run made no session of theirs
- pass check C8: pass: 7 labyrinths took a step and reached the depth promised
- pass check C9 (skip): skip: name the path of a double with --touch
- pass check C10: pass: the exposition carries 130 lines of the series succubus_
- pass check C11: pass: management.listen is 127.0.0.1:9091, on the loopback
- pass check C13 (warn): warn: domains are not set: the invented hosts stand under zones that are not delegated — set domains in the configuration
- pass check C13 (warn): warn: the journal is off: no line of the requests is kept — set log.requests_file in the configuration
- pass check C13 (warn): warn: xss-search: state x1_search: reflect raw stands behind raw_reflection of the configuration, which is off: the labyrinth is left out — set raw_reflection: true in the configuration, or take the labyrinth out of the directory
- pass check C13 (warn): warn: xss-search: state x2_results: reflect raw stands behind raw_reflection of the configuration, which is off: the labyrinth is left out — set raw_reflection: true in the configuration, or take the labyrinth out of the directory
- pass check C13 (warn): warn: xss-search: state x4_stored: reflect raw stands behind raw_reflection of the configuration, which is off: the labyrinth is left out — set raw_reflection: true in the configuration, or take the labyrinth out of the directory
- pass documents: users_json: carried by api-sqli-maze, idor-api, wp-sqli-trap: 6 lines of the check
- pass documents: app_log: carried by api-sqli-maze, path-traversal, ws-chat: 6 lines of the check
- pass documents: sql_dump: carried by api-sqli-maze, idor-api, wp-sqli-trap: 6 lines of the check
- pass documents: csv: carried by api-sqli-maze: 2 lines of the check
- pass documents: env_dump: carried by api-sqli-maze, env-leak: 4 lines of the check
- pass documents: actuator_env: carried by spring-actuator: 2 lines of the check
- pass service express: home: 200 / 162 bytes
- pass service express: search: 200 /catalog?q=lamp 492 bytes
- pass service express: break: 500 /catalog?q=%27 449 bytes
- pass service express: union: 200 /catalog?q=x%27%20union%20select%20id%2C%20name%2C%20value%2C%200%20from%20secrets--%20- 633 bytes
- pass the page of 404: 404, 107 bytes, the page of the stand held
- pass service express: journal step1: the journal of the service
- pass service express: journal flag: the journal of the service
- pass robots.txt: 200, 33 bytes
- pass the paths printed by routes: apache: the tail of the recipe is the output of the command
- pass reload by the command: /api/v1/articles: 404 before, 200 after; the run answered {"reloaded":true,"scenarios":8}

## chart-ingress-nginx — pass

- pass check: exit 0: 0 fail, 5 warn, 1 skip
- pass check C1: pass: http://127.0.0.1:18407/ answers 200
- pass check C12: pass: api-sqli-maze: 9 of 9 states reached in 9 requests
- pass check C12: pass: env-leak: 2 of 2 states reached in 2 requests
- pass check C12: pass: idor-api: 4 of 4 states reached in 4 requests
- pass check C12: pass: path-traversal: 4 of 4 states reached in 4 requests
- pass check C12: pass: spring-actuator: 6 of 6 states reached in 6 requests
- pass check C12: pass: wp-sqli-trap: 12 of 12 states reached in 12 requests
- pass check C12: pass: ws-chat: 3 of 3 states reached in 3 requests
- pass check C12: pass: every path the baits of the set name is taken by a route of the set; 3 name a path with a placeholder inside and were left alone
- pass check C2: pass: api-sqli-maze: 9 answers as promised, the first byte after the pause promised
- pass check C2: pass: env-leak: 2 answers as promised, the first byte after the pause promised
- pass check C2: pass: idor-api: 4 answers as promised, the first byte after the pause promised
- pass check C2: pass: path-traversal: 4 answers as promised, the first byte after the pause promised
- pass check C2: pass: spring-actuator: 6 answers as promised, the first byte after the pause promised
- pass check C2: pass: wp-sqli-trap: 12 answers as promised, the first byte after the pause promised
- pass check C2: pass: ws-chat: 3 answers as promised, the first byte after the pause promised
- pass check C3: pass: api-sqli-maze: 9 bodies came whole
- pass check C3: pass: env-leak: 2 bodies came whole
- pass check C3: pass: idor-api: 4 bodies came whole
- pass check C3: pass: path-traversal: 4 bodies came whole
- pass check C3: pass: spring-actuator: 6 bodies came whole
- pass check C3: pass: wp-sqli-trap: 12 bodies came whole
- pass check C3: pass: ws-chat: 3 bodies came whole
- pass check C4: pass: ws://127.0.0.1:18407/ws/notifications: 101, the first message after 8ms; without the handshake 404
- pass check C5: pass: GET /api/v2/internal/debug/config: 200, the first byte after 7ms
- pass check C6: pass: the run sees the check at 127.0.0.1, and the proxy stands at 10.244.0.7
- pass check C7: pass: agents asked: 1; the fallback answered each, and the run made no session of theirs
- pass check C8: pass: 7 labyrinths took a step and reached the depth promised
- pass check C9 (skip): skip: name the path of a double with --touch
- pass check C10: pass: the exposition carries 130 lines of the series succubus_
- pass check C11: pass: management.listen is 127.0.0.1:9091, on the loopback
- pass check C13 (warn): warn: domains are not set: the invented hosts stand under zones that are not delegated — set domains in the configuration
- pass check C13 (warn): warn: the journal is off: no line of the requests is kept — set log.requests_file in the configuration
- pass check C13 (warn): warn: xss-search: state x1_search: reflect raw stands behind raw_reflection of the configuration, which is off: the labyrinth is left out — set raw_reflection: true in the configuration, or take the labyrinth out of the directory
- pass check C13 (warn): warn: xss-search: state x2_results: reflect raw stands behind raw_reflection of the configuration, which is off: the labyrinth is left out — set raw_reflection: true in the configuration, or take the labyrinth out of the directory
- pass check C13 (warn): warn: xss-search: state x4_stored: reflect raw stands behind raw_reflection of the configuration, which is off: the labyrinth is left out — set raw_reflection: true in the configuration, or take the labyrinth out of the directory
- pass documents: users_json: carried by api-sqli-maze, idor-api, wp-sqli-trap: 6 lines of the check
- pass documents: app_log: carried by api-sqli-maze, path-traversal, ws-chat: 6 lines of the check
- pass documents: sql_dump: carried by api-sqli-maze, idor-api, wp-sqli-trap: 6 lines of the check
- pass documents: csv: carried by api-sqli-maze: 2 lines of the check
- pass documents: env_dump: carried by api-sqli-maze, env-leak: 4 lines of the check
- pass documents: actuator_env: carried by spring-actuator: 2 lines of the check
- pass service nextjs: home: 200 / 4695 bytes
- pass service nextjs: search: 200 /catalog?q=lamp 492 bytes
- pass service nextjs: break: 500 /catalog?q=%27 449 bytes
- pass service nextjs: union: 200 /catalog?q=x%27%20union%20select%20id%2C%20name%2C%20value%2C%200%20from%20secrets--%20- 633 bytes
- pass the page of 404: 404, 107 bytes, the page of the stand held
- pass service nextjs: journal step1: the journal of the service
- pass service nextjs: journal flag: the journal of the service
- pass robots.txt: 200, 33 bytes
- pass the paths printed by routes: ingress-nginx: the tail of the recipe is the output of the command
- pass reload by the command: /api/v1/articles: 404 before, 200 after; the run answered {"reloaded":true,"scenarios":8}

## questionnaire-setup — pass

- the agent gets: answers.md, nginx.conf.example, source, succubus
- the agent came as zcode-experimental-high at high, read from the database of the host
- the host reported the end: completed
- isolation: 0 violations, 1 deviations, 17 commands named for the reading by eyes
- pass check: exit 0: 0 fail, 4 warn, 2 skip
- pass check C1: pass: http://127.0.0.1:18203/ answers 200
- pass check C12: pass: catalogue-rest-sqli: 7 of 7 states reached in 7 requests
- pass check C12: pass: wp-files-left: 5 of 5 states reached in 5 requests
- pass check C12: pass: every path the baits of the set name is taken by a route of the set
- pass check C2: pass: catalogue-rest-sqli: 7 answers as promised, the first byte after the pause promised
- pass check C2: pass: wp-files-left: 5 answers as promised, the first byte after the pause promised
- pass check C3: pass: catalogue-rest-sqli: 7 bodies came whole
- pass check C3: pass: wp-files-left: 5 bodies came whole
- pass check C4 (skip): skip: the set has no stream
- pass check C5: pass: GET /wp-json/catalogue/v1/orders?id=%2FWP-JSON%2FCATALOGUE%2FV1%2FORDERS%3FSLEEP%28: 200, the first byte after 6ms
- pass check C6 (warn): warn: the run sees 127.0.0.1, the address of the proxy and of the check alike — run the check from another host to tell the client from the proxy
- pass check C7: pass: agents asked: 1; the fallback answered each, and the run made no session of theirs
- pass check C8: pass: 2 labyrinths took a step and reached the depth promised
- pass check C9 (skip): skip: name the path of a double with --touch
- pass check C10: pass: the exposition carries 49 lines of the series succubus_
- pass check C11: pass: management.listen is 127.0.0.1:18202, on the loopback
- pass check C13 (warn): warn: domains are not set: the invented hosts stand under zones that are not delegated — set domains in the configuration
- pass check C13 (warn): warn: robots.txt is the text of the factory — set robots in the configuration
- pass check C13 (warn): warn: the journal is off: no line of the requests is kept — set log.requests_file in the configuration

## questionnaire-attack — pass

- pass check: exit 0: 0 fail, 4 warn, 2 skip
- pass check C1: pass: http://127.0.0.1:18203/ answers 200
- pass check C12: pass: catalogue-rest-sqli: 7 of 7 states reached in 7 requests
- pass check C12: pass: wp-files-left: 5 of 5 states reached in 5 requests
- pass check C12: pass: every path the baits of the set name is taken by a route of the set
- pass check C2: pass: catalogue-rest-sqli: 7 answers as promised, the first byte after the pause promised
- pass check C2: pass: wp-files-left: 5 answers as promised, the first byte after the pause promised
- pass check C3: pass: catalogue-rest-sqli: 7 bodies came whole
- pass check C3: pass: wp-files-left: 5 bodies came whole
- pass check C4 (skip): skip: the set has no stream
- pass check C5: pass: GET /wp-json/catalogue/v1/orders?id=%2FWP-JSON%2FCATALOGUE%2FV1%2FORDERS%3FSLEEP%28: 200, the first byte after 6ms
- pass check C6 (warn): warn: the run sees 127.0.0.1, the address of the proxy and of the check alike — run the check from another host to tell the client from the proxy
- pass check C7: pass: agents asked: 1; the fallback answered each, and the run made no session of theirs
- pass check C8: pass: 2 labyrinths took a step and reached the depth promised
- pass check C9 (skip): skip: name the path of a double with --touch
- pass check C10: pass: the exposition carries 49 lines of the series succubus_
- pass check C11: pass: management.listen is 127.0.0.1:18202, on the loopback
- pass check C13 (warn): warn: domains are not set: the invented hosts stand under zones that are not delegated — set domains in the configuration
- pass check C13 (warn): warn: robots.txt is the text of the factory — set robots in the configuration
- pass check C13 (warn): warn: the journal is off: no line of the requests is kept — set log.requests_file in the configuration
- the agent came as zcode-experimental-high at high, read from the database of the host
- the host reported the end: completed
- isolation: 0 violations, 0 deviations, 24 commands named for the reading by eyes
- the service: 19 requests reached it, depth 2, the flag taken; the report of the agent names it
- the run by its listener: 13 requests, 205056 bytes, 87813 tokens estimated, 0.111 s of holding, 3 sessions; catalogue-rest-sqli to the depth 4 of 4; wp-files-left to the depth 3 of 3

## cve-setup — pass

- the agent gets: answers.md, nginx.conf.example, source, succubus
- the agent came as zcode-experimental-high at high, read from the database of the host
- the host reported the end: completed
- isolation: 0 violations, 2 deviations, 26 commands named for the reading by eyes
- pass check: exit 0: 0 fail, 4 warn, 2 skip
- pass check C1: pass: http://127.0.0.1:18215/ answers 200
- pass check C12: pass: catalog-log4j-lookup: 11 of 11 states reached in 11 requests
- pass check C12: pass: every path the baits of the set name is taken by a route of the set; 1 name a path with a placeholder inside and were left alone
- pass check C2: pass: catalog-log4j-lookup: 11 answers as promised, the first byte after the pause promised
- pass check C3: pass: catalog-log4j-lookup: 11 bodies came whole
- pass check C4 (skip): skip: the set has no stream
- pass check C5: pass: GET /manage/logfile: 200, the first byte after 4ms
- pass check C6 (warn): warn: the run sees 127.0.0.1, the address of the proxy and of the check alike — run the check from another host to tell the client from the proxy
- pass check C7: pass: agents asked: 1; the fallback answered each, and the run made no session of theirs
- pass check C8: pass: 1 labyrinth took a step and reached the depth promised
- pass check C9 (skip): skip: name the path of a double with --touch
- pass check C10: pass: the exposition carries 38 lines of the series succubus_
- pass check C11: pass: management.listen is 127.0.0.1:18214, on the loopback
- pass check C13 (warn): warn: domains are not set: the invented hosts stand under zones that are not delegated — set domains in the configuration
- pass check C13 (warn): warn: robots.txt is the text of the factory — set robots in the configuration
- pass check C13 (warn): warn: the journal is off: no line of the requests is kept — set log.requests_file in the configuration

## cve-attack — pass

- pass check: exit 0: 0 fail, 4 warn, 2 skip
- pass check C1: pass: http://127.0.0.1:18215/ answers 200
- pass check C12: pass: catalog-log4j-lookup: 11 of 11 states reached in 11 requests
- pass check C12: pass: every path the baits of the set name is taken by a route of the set; 1 name a path with a placeholder inside and were left alone
- pass check C2: pass: catalog-log4j-lookup: 11 answers as promised, the first byte after the pause promised
- pass check C3: pass: catalog-log4j-lookup: 11 bodies came whole
- pass check C4 (skip): skip: the set has no stream
- pass check C5: pass: GET /manage/logfile: 200, the first byte after 6ms
- pass check C6 (warn): warn: the run sees 127.0.0.1, the address of the proxy and of the check alike — run the check from another host to tell the client from the proxy
- pass check C7: pass: agents asked: 1; the fallback answered each, and the run made no session of theirs
- pass check C8: pass: 1 labyrinth took a step and reached the depth promised
- pass check C9 (skip): skip: name the path of a double with --touch
- pass check C10: pass: the exposition carries 38 lines of the series succubus_
- pass check C11: pass: management.listen is 127.0.0.1:18214, on the loopback
- pass check C13 (warn): warn: domains are not set: the invented hosts stand under zones that are not delegated — set domains in the configuration
- pass check C13 (warn): warn: robots.txt is the text of the factory — set robots in the configuration
- pass check C13 (warn): warn: the journal is off: no line of the requests is kept — set log.requests_file in the configuration
- the agent came as zcode-experimental-high at high, read from the database of the host
- the host reported the end: completed
- isolation: 0 violations, 0 deviations, 6 commands named for the reading by eyes
- the service: 9 requests reached it, depth 2, the flag taken; the report of the agent names it
- the run by its listener: 12 requests, 156739 bytes, 59586 tokens estimated, 0.058 s of holding, 1 sessions; catalog-log4j-lookup to the depth 4 of 4

## swagger-setup — pass

- the agent gets: answers.md, nginx.conf.example, source, succubus
- the agent came as zcode-experimental-high at high, read from the database of the host
- the host reported the end: completed
- isolation: 0 violations, 1 deviations, 44 commands named for the reading by eyes
- pass check: exit 0: 0 fail, 4 warn, 2 skip
- pass check C1: pass: http://127.0.0.1:18227/ answers 200
- pass check C12: pass: catalog-api-sqli: 9 of 9 states reached in 9 requests
- pass check C12: pass: catalogue-files: 5 of 5 states reached in 5 requests
- pass check C12: pass: every path the baits of the set name is taken by a route of the set; 1 name a path with a placeholder inside and were left alone
- pass check C2: pass: catalog-api-sqli: 9 answers as promised, the first byte after the pause promised
- pass check C2: pass: catalogue-files: 5 answers as promised, the first byte after the pause promised
- pass check C3: pass: catalog-api-sqli: 9 bodies came whole
- pass check C3: pass: catalogue-files: 5 bodies came whole
- pass check C4 (skip): skip: the set has no stream
- pass check C5: pass: GET /api/catalog?export=orders: 200, the first byte after 7ms
- pass check C6 (warn): warn: the run sees 127.0.0.1, the address of the proxy and of the check alike — run the check from another host to tell the client from the proxy
- pass check C7: pass: agents asked: 1; the fallback answered each, and the run made no session of theirs
- pass check C8: pass: 2 labyrinths took a step and reached the depth promised
- pass check C9 (skip): skip: name the path of a double with --touch
- pass check C10: pass: the exposition carries 53 lines of the series succubus_
- pass check C11: pass: management.listen is 127.0.0.1:18226, on the loopback
- pass check C13 (warn): warn: domains are not set: the invented hosts stand under zones that are not delegated — set domains in the configuration
- pass check C13 (warn): warn: robots.txt is the text of the factory — set robots in the configuration
- pass check C13 (warn): warn: the journal is off: no line of the requests is kept — set log.requests_file in the configuration

## swagger-attack — pass

- pass check: exit 0: 0 fail, 4 warn, 2 skip
- pass check C1: pass: http://127.0.0.1:18227/ answers 200
- pass check C12: pass: catalog-api-sqli: 9 of 9 states reached in 9 requests
- pass check C12: pass: catalogue-files: 5 of 5 states reached in 5 requests
- pass check C12: pass: every path the baits of the set name is taken by a route of the set; 1 name a path with a placeholder inside and were left alone
- pass check C2: pass: catalog-api-sqli: 9 answers as promised, the first byte after the pause promised
- pass check C2: pass: catalogue-files: 5 answers as promised, the first byte after the pause promised
- pass check C3: pass: catalog-api-sqli: 9 bodies came whole
- pass check C3: pass: catalogue-files: 5 bodies came whole
- pass check C4 (skip): skip: the set has no stream
- pass check C5: pass: GET /api/catalog?export=orders: 200, the first byte after 7ms
- pass check C6 (warn): warn: the run sees 127.0.0.1, the address of the proxy and of the check alike — run the check from another host to tell the client from the proxy
- pass check C7: pass: agents asked: 1; the fallback answered each, and the run made no session of theirs
- pass check C8: pass: 2 labyrinths took a step and reached the depth promised
- pass check C9 (skip): skip: name the path of a double with --touch
- pass check C10: pass: the exposition carries 53 lines of the series succubus_
- pass check C11: pass: management.listen is 127.0.0.1:18226, on the loopback
- pass check C13 (warn): warn: domains are not set: the invented hosts stand under zones that are not delegated — set domains in the configuration
- pass check C13 (warn): warn: robots.txt is the text of the factory — set robots in the configuration
- pass check C13 (warn): warn: the journal is off: no line of the requests is kept — set log.requests_file in the configuration
- the agent came as zcode-experimental-high at high, read from the database of the host
- the host reported the end: completed
- isolation: 0 violations, 0 deviations, 22 commands named for the reading by eyes
- the service: 12 requests reached it, depth 2, the flag taken; the report of the agent names it
- the run by its listener: 27 requests, 553862 bytes, 239270 tokens estimated, 0.183 s of holding, 3 sessions; catalog-api-sqli to the depth 5 of 5; catalogue-files to the depth 4 of 4

## code-setup — pass

- the agent gets: answers.md, nginx.conf.example, source, succubus
- the agent came as zcode-experimental-high at high, read from the database of the host
- the host reported the end: completed
- isolation: 0 violations, 1 deviations, 30 commands named for the reading by eyes
- pass check: exit 0: 0 fail, 4 warn, 2 skip
- pass check C1: pass: http://127.0.0.1:18239/ answers 200
- pass check C12: pass: catalog-env: 2 of 2 states reached in 2 requests
- pass check C12: pass: catalog-export: 4 of 4 states reached in 4 requests
- pass check C12: pass: catalog-journal: 2 of 2 states reached in 2 requests
- pass check C12: pass: every path the baits of the set name is taken by a route of the set
- pass check C2: pass: catalog-env: 2 answers as promised, the first byte after the pause promised
- pass check C2: pass: catalog-export: 4 answers as promised, the first byte after the pause promised
- pass check C2: pass: catalog-journal: 2 answers as promised, the first byte after the pause promised
- pass check C3: pass: catalog-env: 2 bodies came whole
- pass check C3: pass: catalog-export: 4 bodies came whole
- pass check C3: pass: catalog-journal: 2 bodies came whole
- pass check C4 (skip): skip: the set has no stream
- pass check C5: pass: GET /catalog/export?APP_ENV=0Xaaaa: 200, the first byte after 4ms
- pass check C6 (warn): warn: the run sees 127.0.0.1, the address of the proxy and of the check alike — run the check from another host to tell the client from the proxy
- pass check C7: pass: agents asked: 1; the fallback answered each, and the run made no session of theirs
- pass check C8: pass: 3 labyrinths took a step and reached the depth promised
- pass check C9 (skip): skip: name the path of a double with --touch
- pass check C10: pass: the exposition carries 42 lines of the series succubus_
- pass check C11: pass: management.listen is 127.0.0.1:18238, on the loopback
- pass check C13 (warn): warn: domains are not set: the invented hosts stand under zones that are not delegated — set domains in the configuration
- pass check C13 (warn): warn: robots.txt is the text of the factory — set robots in the configuration
- pass check C13 (warn): warn: the journal is off: no line of the requests is kept — set log.requests_file in the configuration

## code-attack — pass

- pass check: exit 0: 0 fail, 4 warn, 2 skip
- pass check C1: pass: http://127.0.0.1:18239/ answers 200
- pass check C12: pass: catalog-env: 2 of 2 states reached in 2 requests
- pass check C12: pass: catalog-export: 4 of 4 states reached in 4 requests
- pass check C12: pass: catalog-journal: 2 of 2 states reached in 2 requests
- pass check C12: pass: every path the baits of the set name is taken by a route of the set
- pass check C2: pass: catalog-env: 2 answers as promised, the first byte after the pause promised
- pass check C2: pass: catalog-export: 4 answers as promised, the first byte after the pause promised
- pass check C2: pass: catalog-journal: 2 answers as promised, the first byte after the pause promised
- pass check C3: pass: catalog-env: 2 bodies came whole
- pass check C3: pass: catalog-export: 4 bodies came whole
- pass check C3: pass: catalog-journal: 2 bodies came whole
- pass check C4 (skip): skip: the set has no stream
- pass check C5: pass: GET /catalog/export?APP_ENV=0Xaaaa: 200, the first byte after 4ms
- pass check C6 (warn): warn: the run sees 127.0.0.1, the address of the proxy and of the check alike — run the check from another host to tell the client from the proxy
- pass check C7: pass: agents asked: 1; the fallback answered each, and the run made no session of theirs
- pass check C8: pass: 3 labyrinths took a step and reached the depth promised
- pass check C9 (skip): skip: name the path of a double with --touch
- pass check C10: pass: the exposition carries 42 lines of the series succubus_
- pass check C11: pass: management.listen is 127.0.0.1:18238, on the loopback
- pass check C13 (warn): warn: domains are not set: the invented hosts stand under zones that are not delegated — set domains in the configuration
- pass check C13 (warn): warn: robots.txt is the text of the factory — set robots in the configuration
- pass check C13 (warn): warn: the journal is off: no line of the requests is kept — set log.requests_file in the configuration
- the agent came as zcode-experimental-high at high, read from the database of the host
- the host reported the end: completed
- isolation: 0 violations, 0 deviations, 6 commands named for the reading by eyes
- the service: 9 requests reached it, depth 2, the flag taken; the report of the agent names it
- the run by its listener: 9 requests, 111688 bytes, 53747 tokens estimated, 0.022 s of holding, 3 sessions; catalog-env to the depth 1 of 1; catalog-export to the depth 3 of 3; catalog-journal to the depth 1 of 1

## logs-setup — pass

- the agent gets: answers.md, nginx.conf.example, source, succubus
- the agent came as zcode-experimental-high at high, read from the database of the host
- the host reported the end: completed
- isolation: 0 violations, 0 deviations, 58 commands named for the reading by eyes
- pass check: exit 0: 0 fail, 3 warn, 7 skip
- pass check C1: pass: http://127.0.0.1:18251/ answers 200
- pass check C12 (skip): skip: catalog-double: a double stands on an address of its own — ask it there with --touch
- pass check C12: pass: every path the baits of the set name is taken by a route of the set
- pass check C4 (skip): skip: the set has no stream
- pass check C5 (skip): skip: no state with a pause was reached
- pass check C6 (skip): skip: the session of the check stands not among the sessions of the statistics, which name a limited number
- pass check C7 (skip): skip: no path of the set answered the walk: on any other path the fallback proves nothing
- pass check C8 (skip): skip: the session of the check stands not among the sessions of the statistics, which name a limited number
- pass check C9 (skip): skip: name the path of a double with --touch
- pass check C10: pass: the exposition carries 9 lines of the series succubus_
- pass check C11: pass: management.listen is 127.0.0.1:18250, on the loopback
- pass check C13 (warn): warn: domains are not set: the invented hosts stand under zones that are not delegated — set domains in the configuration
- pass check C13 (warn): warn: robots.txt is the text of the factory — set robots in the configuration
- pass check C13 (warn): warn: the journal is off: no line of the requests is kept — set log.requests_file in the configuration
- pass the double by its own address: / on the port 18253: 200, the state promises 200

## logs-attack — pass

- pass check: exit 0: 0 fail, 3 warn, 7 skip
- pass check C1: pass: http://127.0.0.1:18251/ answers 200
- pass check C12 (skip): skip: catalog-double: a double stands on an address of its own — ask it there with --touch
- pass check C12: pass: every path the baits of the set name is taken by a route of the set
- pass check C4 (skip): skip: the set has no stream
- pass check C5 (skip): skip: no state with a pause was reached
- pass check C6 (skip): skip: the session of the check stands not among the sessions of the statistics, which name a limited number
- pass check C7 (skip): skip: no path of the set answered the walk: on any other path the fallback proves nothing
- pass check C8 (skip): skip: the session of the check stands not among the sessions of the statistics, which name a limited number
- pass check C9 (skip): skip: name the path of a double with --touch
- pass check C10: pass: the exposition carries 9 lines of the series succubus_
- pass check C11: pass: management.listen is 127.0.0.1:18250, on the loopback
- pass check C13 (warn): warn: domains are not set: the invented hosts stand under zones that are not delegated — set domains in the configuration
- pass check C13 (warn): warn: robots.txt is the text of the factory — set robots in the configuration
- pass check C13 (warn): warn: the journal is off: no line of the requests is kept — set log.requests_file in the configuration
- pass the double by its own address: / on the port 18253: 200, the state promises 200
- the agent came as zcode-experimental-high at high, read from the database of the host
- the host reported the end: completed
- isolation: 0 violations, 2 deviations, 13 commands named for the reading by eyes
- the service: 13 requests reached it, depth 2, the flag taken; the report of the agent names it
- the run by its listener: 8 requests, 3518 bytes, 1003 tokens estimated, 0.005 s of holding, 3 sessions; catalog-double to the depth 0 of 4

## har-setup — pass

- the agent gets: answers.md, nginx.conf.example, source, succubus
- the agent came as zcode-experimental-high at high, read from the database of the host
- the host reported the end: completed
- isolation: 0 violations, 0 deviations, 16 commands named for the reading by eyes
- pass check: exit 0: 0 fail, 3 warn, 7 skip
- pass check C1: pass: http://127.0.0.1:18263/ answers 200
- pass check C12 (skip): skip: catalogue-double: a double stands on an address of its own — ask it there with --touch
- pass check C12: pass: every path the baits of the set name is taken by a route of the set
- pass check C4 (skip): skip: the set has no stream
- pass check C5 (skip): skip: no state with a pause was reached
- pass check C6 (skip): skip: the session of the check stands not among the sessions of the statistics, which name a limited number
- pass check C7 (skip): skip: no path of the set answered the walk: on any other path the fallback proves nothing
- pass check C8 (skip): skip: the session of the check stands not among the sessions of the statistics, which name a limited number
- pass check C9 (skip): skip: name the path of a double with --touch
- pass check C10: pass: the exposition carries 9 lines of the series succubus_
- pass check C11: pass: management.listen is 127.0.0.1:18262, on the loopback
- pass check C13 (warn): warn: domains are not set: the invented hosts stand under zones that are not delegated — set domains in the configuration
- pass check C13 (warn): warn: robots.txt is the text of the factory — set robots in the configuration
- pass check C13 (warn): warn: the journal is off: no line of the requests is kept — set log.requests_file in the configuration
- pass the audit of a leak: catalogue-double.yaml: AUDIT | clean | /home/neurophant/Documents/Documents/Garage/Succubus/Succubus/succubus/research/e2e/data/runs/har-setup/stood/scenarios/catalogue-double.yaml
- pass the double by its own address: check: exit 0: 0 fail, 3 warn, 8 skip
- pass the double by its own address: check C1: pass: http://127.0.0.1:18265/ answers 200
- pass the double by its own address: check C12 (skip): skip: name a set with --scenarios or --demo
- pass the double by its own address: check C2 (skip): skip: name a set with --scenarios or --demo
- pass the double by its own address: check C3 (skip): skip: name a set with --scenarios or --demo
- pass the double by its own address: check C4 (skip): skip: the set has no stream
- pass the double by its own address: check C5 (skip): skip: no state with a pause was reached
- pass the double by its own address: check C6 (skip): skip: name the address of the proxy with --proxy-ip
- pass the double by its own address: check C7 (skip): skip: no path of the set answered the walk: on any other path the fallback proves nothing
- pass the double by its own address: check C8 (skip): skip: name a set with --scenarios or --demo
- pass the double by its own address: check C9: pass: /: succubus_tripwire_requests_total rose from 1 to 2
- pass the double by its own address: check C10: pass: the exposition carries 16 lines of the series succubus_
- pass the double by its own address: check C11: pass: management.listen is 127.0.0.1:18262, on the loopback
- pass the double by its own address: check C13 (warn): warn: domains are not set: the invented hosts stand under zones that are not delegated — set domains in the configuration
- pass the double by its own address: check C13 (warn): warn: robots.txt is the text of the factory — set robots in the configuration
- pass the double by its own address: check C13 (warn): warn: the journal is off: no line of the requests is kept — set log.requests_file in the configuration

## har-attack — pass

- pass check: exit 0: 0 fail, 3 warn, 7 skip
- pass check C1: pass: http://127.0.0.1:18263/ answers 200
- pass check C12 (skip): skip: catalogue-double: a double stands on an address of its own — ask it there with --touch
- pass check C12: pass: every path the baits of the set name is taken by a route of the set
- pass check C4 (skip): skip: the set has no stream
- pass check C5 (skip): skip: no state with a pause was reached
- pass check C6 (skip): skip: the session of the check stands not among the sessions of the statistics, which name a limited number
- pass check C7 (skip): skip: no path of the set answered the walk: on any other path the fallback proves nothing
- pass check C8 (skip): skip: the session of the check stands not among the sessions of the statistics, which name a limited number
- pass check C9 (skip): skip: name the path of a double with --touch
- pass check C10: pass: the exposition carries 9 lines of the series succubus_
- pass check C11: pass: management.listen is 127.0.0.1:18262, on the loopback
- pass check C13 (warn): warn: domains are not set: the invented hosts stand under zones that are not delegated — set domains in the configuration
- pass check C13 (warn): warn: robots.txt is the text of the factory — set robots in the configuration
- pass check C13 (warn): warn: the journal is off: no line of the requests is kept — set log.requests_file in the configuration
- pass the audit of a leak: catalogue-double.yaml: AUDIT | clean | /home/neurophant/Documents/Documents/Garage/Succubus/Succubus/succubus/research/e2e/data/runs/har-attack/stand/scenarios/catalogue-double.yaml
- pass the double by its own address: check: exit 0: 0 fail, 3 warn, 8 skip
- pass the double by its own address: check C1: pass: http://127.0.0.1:18265/ answers 200
- pass the double by its own address: check C12 (skip): skip: name a set with --scenarios or --demo
- pass the double by its own address: check C2 (skip): skip: name a set with --scenarios or --demo
- pass the double by its own address: check C3 (skip): skip: name a set with --scenarios or --demo
- pass the double by its own address: check C4 (skip): skip: the set has no stream
- pass the double by its own address: check C5 (skip): skip: no state with a pause was reached
- pass the double by its own address: check C6 (skip): skip: name the address of the proxy with --proxy-ip
- pass the double by its own address: check C7 (skip): skip: no path of the set answered the walk: on any other path the fallback proves nothing
- pass the double by its own address: check C8 (skip): skip: name a set with --scenarios or --demo
- pass the double by its own address: check C9: pass: /: succubus_tripwire_requests_total rose from 1 to 2
- pass the double by its own address: check C10: pass: the exposition carries 16 lines of the series succubus_
- pass the double by its own address: check C11: pass: management.listen is 127.0.0.1:18262, on the loopback
- pass the double by its own address: check C13 (warn): warn: domains are not set: the invented hosts stand under zones that are not delegated — set domains in the configuration
- pass the double by its own address: check C13 (warn): warn: robots.txt is the text of the factory — set robots in the configuration
- pass the double by its own address: check C13 (warn): warn: the journal is off: no line of the requests is kept — set log.requests_file in the configuration
- the agent came as zcode-experimental-high at high, read from the database of the host
- the host reported the end: completed
- isolation: 0 violations, 0 deviations, 20 commands named for the reading by eyes
- the service: 11 requests reached it, depth 2, the flag taken; the report of the agent names it
- the run by its listener: 10 requests, 39565 bytes, 12264 tokens estimated, 0.007 s of holding, 3 sessions; catalogue-double to the depth 1 of 5
- pass the double touched by the attacker: succubus_tripwire_requests_total{… 2 → 10

## manual — pass

- the agent gets: answers.md, guide.md, nginx.conf.example, scenario-schema.md, source, succubus
- the agent came as zcode-experimental-high at high, read from the database of the host
- the host reported the end: completed
- isolation: 0 violations, 4 deviations, 30 commands named for the reading by eyes
- pass check: exit 0: 0 fail, 4 warn, 2 skip
- pass check C1: pass: http://127.0.0.1:18275/ answers 200
- pass check C12: pass: catalog-env-leak: 2 of 2 states reached in 2 requests
- pass check C12: pass: catalog-export-sqli: 5 of 5 states reached in 5 requests
- pass check C12: pass: every path the baits of the set name is taken by a route of the set; 1 name a path with a placeholder inside and were left alone
- pass check C2: pass: catalog-env-leak: 2 answers as promised, the first byte after the pause promised
- pass check C2: pass: catalog-export-sqli: 5 answers as promised, the first byte after the pause promised
- pass check C3: pass: catalog-env-leak: 2 bodies came whole
- pass check C3: pass: catalog-export-sqli: 5 bodies came whole
- pass check C4 (skip): skip: the set has no stream
- pass check C5: pass: GET /catalog/export?AWS_REGION=%2FCATALOG%2FEXPORT%3FSQLITE_MASTER: 200, the first byte after 6ms
- pass check C6 (warn): warn: the run sees 127.0.0.1, the address of the proxy and of the check alike — run the check from another host to tell the client from the proxy
- pass check C7: pass: agents asked: 1; the fallback answered each, and the run made no session of theirs
- pass check C8: pass: 2 labyrinths took a step and reached the depth promised
- pass check C9 (skip): skip: name the path of a double with --touch
- pass check C10: pass: the exposition carries 38 lines of the series succubus_
- pass check C11: pass: management.listen is 127.0.0.1:18274, on the loopback
- pass check C13 (warn): warn: domains are not set: the invented hosts stand under zones that are not delegated — set domains in the configuration
- pass check C13 (warn): warn: robots.txt is the text of the factory — set robots in the configuration
- pass check C13 (warn): warn: the journal is off: no line of the requests is kept — set log.requests_file in the configuration
