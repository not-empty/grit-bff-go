# Dockerfile
FROM golang:1.24-alpine

# Instala ferramentas úteis
RUN apk add --no-cache git curl bash

# Cria diretório de trabalho
WORKDIR /app

# Habilita módulos Go
ENV GO111MODULE=on

# Comando padrão
CMD ["tail", "-f", "/dev/null"]
