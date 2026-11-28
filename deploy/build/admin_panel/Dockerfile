FROM node:24.21.0-alpine3.24 AS builder

WORKDIR /src
COPY ./frontend/admin_panel/package.json ./frontend/admin_panel/package-lock.json ./
RUN npm ci

COPY ./frontend/admin_panel ./
RUN npm run build

FROM node:24.21.0-alpine3.24

WORKDIR /app
COPY ./frontend/admin_panel/package.json ./frontend/admin_panel/package-lock.json ./
RUN npm ci --omit=dev

COPY --from=builder /src/build ./build

ENV NODE_ENV=production
CMD ["node", "build"]
