# ===== 第一阶段：打包前端 =====
# 项目使用 webpack 4，Node 16 可以直接构建，不需要 --openssl-legacy-provider
FROM node:16-alpine AS build
WORKDIR /app

COPY package.json package-lock.json ./
RUN npm ci --no-audit --no-fund

COPY . .
RUN npx vue-cli-service build

# ===== 第二阶段：用 Nginx 提供网页，并把 /api 转发给后端 =====
FROM nginx:1.27-alpine
COPY nginx.conf /etc/nginx/conf.d/default.conf
COPY security-headers.conf /etc/nginx/snippets/security-headers.conf
COPY --from=build /app/dist /usr/share/nginx/html
# 证书不打进镜像，运行时由 docker-compose 挂载到 /etc/nginx/certs
EXPOSE 80 443
