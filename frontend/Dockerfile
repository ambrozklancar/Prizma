FROM caddy:2.11.9-alpine AS server
COPY Caddyfile /etc/caddy/Caddyfile
EXPOSE 80 8088

# FRONTEND_BUILD=prebuilt: uses frontend/dist from the NAS package, so the NAS
# needs no access to the npm registry. Keep this stage before "build": builders
# without BuildKit run every stage up to the chosen one.
FROM server AS prebuilt
COPY dist /srv

FROM node:24-alpine AS build
WORKDIR /src
COPY package.json package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY . .
RUN npm run build

# FRONTEND_BUILD=release: builds the interface from source.
FROM server AS release
COPY --from=build /src/dist /srv
