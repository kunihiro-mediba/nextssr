FROM node:24.14.0-trixie-slim AS devdeps
ENV NODE_ENV=development
WORKDIR /app
COPY ./package.json ./package-lock.json ./
RUN npm ci

FROM node:24.14.0-trixie-slim AS builder
ENV NODE_ENV=development
ENV NEXT_TELEMETRY_DISABLED=1
WORKDIR /app
COPY . .
COPY --from=devdeps /app/node_modules ./node_modules
RUN npm run build

FROM gcr.io/distroless/nodejs24-debian13:nonroot AS production
ENV TZ=Asia/Tokyo
ENV NODE_ENV=production
ENV PORT=3000
ENV NEXT_TELEMETRY_DISABLED=1
WORKDIR /app
COPY --from=builder /app/.next/standalone ./
COPY --from=builder /app/.next/static ./.next/static
COPY --from=builder /app/public ./public
EXPOSE 3000
CMD ["/app/server.js"]
