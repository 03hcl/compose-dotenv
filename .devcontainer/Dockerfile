# syntax=docker/dockerfile:1
# check=error=true

ARG GOLANG_VERSION="tip"
ARG DEBIAN_VERSION="trixie"
ARG DOCKER_VERSION=""

ARG GOLANG_TAG="${GOLANG_VERSION:+${GOLANG_VERSION}-}${DEBIAN_VERSION}"
ARG DOCKER_TAG="${DOCKER_VERSION:+${DOCKER_VERSION}-}cli"

FROM docker:${DOCKER_TAG} AS docker-cli

###############################################################################

FROM golang:${GOLANG_TAG} AS final

# for DooD
COPY --from=docker-cli "/usr/local/bin/docker" "/usr/local/bin/docker"
COPY --from=docker-cli "/usr/local/libexec/docker/cli-plugins" "/usr/local/libexec/docker/cli-plugins"

# hadolint ignore=DL3008
RUN --mount=type=cache,target=/var/cache/apt,sharing=locked \
    --mount=type=cache,target=/var/lib/apt,sharing=locked \
    apt-get update \
    && DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends \
        bash-completion \
        fd-find \
        # gawk \
        git \
        htop \
        # jq \
        less \
        # rsync \
        sudo \
        tree \
        unzip \
        # xxd \
        zip
RUN ln -fs "/usr/bin/fdfind" "/usr/local/bin/fd"
COPY --from=hadolint/hadolint:2.12.0-debian "/bin/hadolint" "/usr/local/bin/hadolint"
COPY --from=golangci/golangci-lint:v2.8.0 "/usr/bin/golangci-lint" "/usr/local/bin/golangci-lint"
RUN go install -v golang.org/x/tools/cmd/goimports@v0.41.0 \
    && go install -v golang.org/x/tools/gopls@v0.21.0

# for ja-jp env
# hadolint ignore=DL3008
RUN --mount=type=cache,target=/var/cache/apt,sharing=locked \
    --mount=type=cache,target=/var/lib/apt,sharing=locked \
    apt-get install -y --no-install-recommends \
        locales-all \
        manpages-ja \
        manpages-ja-dev \
        task-japanese
RUN ln -nfs "/usr/share/zoneinfo/Asia/Tokyo" "/etc/localtime"
ENV LANG="ja_JP.UTF-8" \
    LANGUAGE="ja_JP:ja" \
    LC_ALL="ja_JP.UTF-8" \
    TZ="Asia/Tokyo"

# for local user
ARG DOCKER_GID \
    GID \
    GNAME \
    UID \
    UNAME
# hadolint ignore=SC3028
RUN groupadd -g "${GID}" "${GNAME}" \
    && groupadd -g "${DOCKER_GID}" docker \
    && useradd -l -m -u "${UID}" -g "${GID}" -s "/bin/bash" "${UNAME}" \
    && printf "%s ALL=(ALL:ALL) NOPASSWD: ALL\n" "${UNAME}" >> "/etc/sudoers.d/${UNAME}" \
    && gpasswd -a "${UNAME}" docker

ARG DEV_IMAGE_VERSION
ENV DEV_IMAGE_VERSION="${DEV_IMAGE_VERSION}"

USER "${UNAME}"
WORKDIR "/home/${UNAME}"

# for VS Code
RUN mkdir "/home/${UNAME}/.vscode-server"
