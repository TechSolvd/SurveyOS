FROM node:26-bookworm-slim AS build
WORKDIR /src
COPY package.json pnpm-lock.yaml pnpm-workspace.yaml ./
RUN npm install --global pnpm@12.30.1 && pnpm install --frozen-lockfile
COPY index.html components.json tsconfig*.json vite.config.ts ./
COPY public public
COPY src src
RUN pnpm exec vp test && pnpm run build

FROM nginx:alpine
COPY --from=build /src/dist /usr/share/nginx/html
COPY nginx.conf /etc/nginx/conf.d/default.conf
