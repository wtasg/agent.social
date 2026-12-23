# ---- build ----
FROM node:24-alpine AS build
WORKDIR /app

COPY package.json package-lock.json* ./
RUN npm install --no-audit --no-fund

COPY . .
RUN npm run build

# ---- run (zero-dependency static server + api proxy) ----
FROM node:24-alpine
WORKDIR /app
ENV NODE_ENV=production
COPY --from=build /app/dist ./dist
COPY serve.mjs ./
EXPOSE 11081
USER node
CMD ["node", "serve.mjs"]
