FROM golang:1.23.3-alpine3.20 AS prod

ENV WORK_DIR=/app \
    GOMAXPROCS=1

WORKDIR $WORK_DIR
COPY ./app $WORK_DIR/app
CMD ["./app", "--config", "config/config.yaml"]

FROM golang:1.23.3-alpine3.20 AS dev

ARG UID=1000
ARG GID=1000
ARG USER=pc
ARG GOMAXPROCS=1

ENV USER=${USER} \
    UID=${UID} \
    GID=${GID} \
    GOMAXPROCS=1

RUN echo "Debug info"

RUN echo "Debug info: GID=${GID}, USER=${USER}, UID=${UID}" && \
    if ! addgroup -g ${GID} -S ${USER}; then echo "Group already exists"; fi && \
    if ! adduser -u ${UID} -D -S -G ${USER} ${USER}; then echo "User already exists"; fi

RUN go install github.com/air-verse/air@latest
RUN chown ${USER}:${USER} -R /go

EXPOSE 8443

USER $USER
WORKDIR /home/$USER