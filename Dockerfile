# ---------- Backend build ----------
FROM golang:1.25-alpine AS api-build

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o api cmd/api/main.go
RUN go build -o im-gateway cmd/im-gateway/main.go

FROM alpine:3.20.1 AS prod
WORKDIR /app
COPY --from=api-build /app/api /app/api
EXPOSE ${PORT}
CMD ["./api"]

FROM alpine:3.20.1 AS im-gateway
WORKDIR /app
COPY --from=api-build /app/im-gateway /app/im-gateway
EXPOSE ${IM_GATEWAY_PORT}
CMD ["./im-gateway"]

# ---------- Frontend build ----------
FROM node:20 AS frontend-build
WORKDIR /frontend

COPY frontend/package*.json ./
RUN npm install
COPY frontend/. .
RUN npm run build

FROM node:20-slim AS frontend
WORKDIR /app
COPY --from=frontend-build /frontend/.next /app/.next
COPY --from=frontend-build /frontend/package*.json /app/
COPY --from=frontend-build /frontend/public /app/public
COPY --from=frontend-build /frontend/node_modules /app/node_modules
EXPOSE 3000
CMD ["npx", "next", "start", "-p", "3000"]
