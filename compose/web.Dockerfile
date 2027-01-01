FROM node:24-alpine AS build
WORKDIR /src
RUN npm install -g pnpm@10.28.2
ARG WEB
COPY web/$WEB/package.json web/$WEB/pnpm-lock.yaml ./
RUN pnpm install --frozen-lockfile
COPY web/$WEB/ ./
RUN pnpm build
FROM nginx:alpine
COPY --from=build /src/dist/ /usr/share/nginx/html/
COPY compose/site.conf.template /etc/nginx/templates/default.conf.template
