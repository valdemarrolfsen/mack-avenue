FROM golang:1.25-bookworm AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /out/mack ./app

FROM node:22-bookworm-slim
RUN apt-get update \
 && apt-get install -y --no-install-recommends git make ca-certificates \
 && rm -rf /var/lib/apt/lists/* \
 && npm install --global \
      @earendil-works/pi-coding-agent@1.10.0 \
      @anthropic-ai/claude-code@2.1.353 \
 && npm cache clean --force
COPY --from=build /out/mack /usr/local/bin/mack
RUN useradd --create-home --home-dir /home/mack --shell /bin/bash --uid 10001 mackuser
USER mackuser
ENV HOME=/home/mack
WORKDIR /home/mack
EXPOSE 8080
ENTRYPOINT ["mack"]
CMD ["serve"]
