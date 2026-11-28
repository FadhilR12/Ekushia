FROM node:24.21.0-alpine3.24 AS builder

WORKDIR /src
COPY ./frontend/public_web/package.json ./frontend/public_web/package-lock.json ./
RUN npm ci

COPY ./frontend/public_web ./
RUN npm run build

FROM node:24.21.0-alpine3.24

WORKDIR /app
COPY ./frontend/public_web/package.json ./frontend/public_web/package-lock.json ./
RUN npm ci --omit=dev

COPY --from=builder /src/build ./build

ENV NODE_ENV=production
CMD ["node", "build"]
