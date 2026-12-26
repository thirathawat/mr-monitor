FROM node:26-alpine AS client
WORKDIR /app
COPY package.json package-lock.json ./
RUN npm ci
COPY index.html tsconfig.json vite.config.ts ./
COPY public ./public
COPY src ./src
RUN npm run build

FROM golang:1.27.5-alpine AS server
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 go build -trimpath -o /mrmonitor ./cmd/mrmonitor

FROM alpine:3.25
WORKDIR /app
RUN addgroup -S app && adduser -S app -G app && install -d -o app -g app /data
COPY --from=server /mrmonitor ./mrmonitor
COPY --from=client /app/dist ./dist
USER app
# A container has a network of its own. Whoever publishes the port decides who can
# reach it.
ENV HOST=0.0.0.0 DATABASE_PATH=/data/marks.db
VOLUME /data
EXPOSE 8080
ENTRYPOINT ["./mrmonitor"]
