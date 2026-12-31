FROM scratch
WORKDIR /app
COPY bin/server ./server
COPY configs/config.yaml configs/config.prod.yaml ./configs/
USER 65532:65532
ENV APP_ENV=prod GIN_MODE=release SERVER_HOST=0.0.0.0 SERVER_PORT=8000
EXPOSE 8000
ENTRYPOINT ["/app/server"]
