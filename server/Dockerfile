FROM golang:1.22-alpine AS build

WORKDIR /app
COPY . .

# 这里故意不在当前脚手架阶段执行 go mod download。
# 后续接力时先运行 go mod tidy 再 build。
RUN go build -o /out/yuyin-api ./cmd/api

FROM alpine:3.20

WORKDIR /app
COPY --from=build /out/yuyin-api /usr/local/bin/yuyin-api

EXPOSE 3000
CMD ["yuyin-api"]
