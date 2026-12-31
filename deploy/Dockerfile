FROM scratch
WORKDIR /app
COPY bin/server ./server
USER 65532:65532
ENV APP_ENV=prod
EXPOSE 8000
ENTRYPOINT ["/app/server"]
