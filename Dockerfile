# syntax=docker/dockerfile:1

# The production image of Porter (episode 77): one image for the web
# server, the queue worker, the scheduler, the WebSocket server and the
# SSR server. compose.production.yaml builds it and runs each role.

# The pages: the CSS and JavaScript of public/build, and the SSR bundle.
FROM node:24-alpine AS pages
WORKDIR /src
COPY package.json package-lock.json ./
RUN --mount=type=cache,target=/root/.npm npm ci --no-audit --no-fund
COPY . .
# The browser's WebSocket address is written into the JavaScript: the
# proxy's address, which sends /app to the WebSocket server.
ARG VITE_PUSHER_APP_KEY=golara
ARG VITE_PUSHER_HOST=localhost
ARG VITE_PUSHER_PORT=8090
ENV VITE_PUSHER_APP_KEY=$VITE_PUSHER_APP_KEY VITE_PUSHER_HOST=$VITE_PUSHER_HOST VITE_PUSHER_PORT=$VITE_PUSHER_PORT
RUN npm run build

# The program, with libvips for the pictures (episode 40): cgo and the
# "vips" build tag.
FROM golang:1.27-alpine AS build
RUN apk add --no-cache build-base pkgconf vips-dev
WORKDIR /src
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY . .
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=1 go build -tags vips -trimpath -ldflags="-s -w" -o /out/app ./cmd/app

# What runs: the program, libvips, weasyprint for the PDFs (episode 50)
# with the PDF's font, and Node for the SSR server (episode 65).
FROM alpine:3.22
RUN apk add --no-cache vips weasyprint font-dejavu libstdc++ ca-certificates tzdata \
 && addgroup -S app && adduser -S -G app app
COPY --from=node:24-alpine /usr/local/bin/node /usr/local/bin/node
WORKDIR /srv
COPY --from=build /out/app /srv/app
COPY --from=pages /src/public /srv/public
COPY --from=pages /src/bootstrap/ssr /srv/bootstrap/ssr
COPY lang /srv/lang
# Written at run time: the files (storage/app) and the reporting database
# (database/), each on a volume that the containers share.
COPY --chown=app:app storage /srv/storage
RUN install -d -o app -g app /srv/database
USER app
ENV APP_ENV=production
# The version /health shows (episode 78): deploy/update.sh passes
# git describe.
ARG APP_VERSION=dev
ENV APP_VERSION=$APP_VERSION
EXPOSE 8000
ENTRYPOINT ["/srv/app"]
CMD ["serve", "--host=0.0.0.0", "--port=8000"]
