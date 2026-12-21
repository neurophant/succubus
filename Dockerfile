# syntax=docker/dockerfile:1
# SPDX-License-Identifier: MIT

# The build of the binary: a static one, stripped, with the version the build is given.
FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG VERSION=dev
RUN CGO_ENABLED=0 go build -trimpath \
      -ldflags="-s -w -X main.version=${VERSION}" \
      -o /out/succubus ./cmd/succubus

# The image of the run: the binary, the scenarios of the release, the configuration with its
# defaults and the licenses, on a base that carries no shell and no package manager and runs
# as its own user without privileges.
FROM gcr.io/distroless/static:nonroot
COPY --from=build /out/succubus /succubus
COPY --from=build /src/scenarios /scenarios
COPY --from=build /src/configs/config.example.yaml /etc/succubus/config.yaml
COPY --from=build /src/LICENSE /src/NOTICE /licenses/
COPY --from=build /src/docs/THIRD_PARTY_LICENSES.md /licenses/
VOLUME ["/scenarios"]
EXPOSE 8080 9091
ENTRYPOINT ["/succubus"]
CMD ["serve", "-config", "/etc/succubus/config.yaml", "-scenarios", "/scenarios", "-log-format", "json"]
