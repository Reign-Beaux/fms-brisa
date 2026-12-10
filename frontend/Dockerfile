FROM --platform=$BUILDPLATFORM node:24.22.3-alpine3.24 AS build
WORKDIR /app
RUN npm install -g pnpm@12.23.0
COPY package.json pnpm-lock.yaml pnpm-workspace.yaml ./
RUN pnpm install --frozen-lockfile
COPY . .
RUN pnpm build

FROM nginx:1.29.4-alpine
COPY --from=build /app/dist /usr/share/nginx/html
COPY nginx.conf.template /etc/nginx/templates/default.conf.template
COPY --chmod=755 docker-entrypoint.d/10-check-backend-url.sh /docker-entrypoint.d/10-check-backend-url.sh
EXPOSE 80
