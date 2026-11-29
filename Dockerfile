# syntax=docker/dockerfile:1.7
#
# Call of Duty 2 (1.3) dedicated server + zk_libcod (security fixes, rate
# limiting, 1.0/1.2 proxy). Contains NO game data: the original iw_*.iwd /
# localized_*.iwd files are mounted at runtime from your own game copy.
#
# cod2_lnxded is the official, freely distributed Linux 1.3 server binary
# (bundled in the zk_libcod repository; md5 fefed4c4909fb7c5c13b13a003f5ccf7,
# identical to the one shipped by CoD2x).

ARG ZK_LIBCOD_REPO=https://github.com/ibuddieat/zk_libcod.git
# Pinned commit (2026-11-15). Bump deliberately, test, then push.
ARG ZK_LIBCOD_REF=324201408c57840719ed83357b8ab155d07fccc7

# ---------------------------------------------------------------- build
FROM --platform=linux/amd64 ubuntu:24.04 AS build
ARG ZK_LIBCOD_REPO
ARG ZK_LIBCOD_REF
ENV DEBIAN_FRONTEND=noninteractive
RUN dpkg --add-architecture i386 \
 && apt-get update \
 && apt-get install -y --no-install-recommends \
      ca-certificates git gcc-multilib g++-multilib libstdc++5:i386 \
 && rm -rf /var/lib/apt/lists/*
WORKDIR /src
RUN git init -q zk && cd zk \
 && git remote add origin "$ZK_LIBCOD_REPO" \
 && git fetch -q --depth 1 origin "$ZK_LIBCOD_REF" \
 && git checkout -q FETCH_HEAD
WORKDIR /src/zk/code
RUN ./doit.sh nomysql nospeex \
 && test -f bin/libcod2.so \
 && echo "fefed4c4909fb7c5c13b13a003f5ccf7  ../cod2_lnxded" | md5sum -c -

# -------------------------------------------------------------- runtime
FROM --platform=linux/amd64 ubuntu:24.04
ENV DEBIAN_FRONTEND=noninteractive
RUN dpkg --add-architecture i386 \
 && apt-get update \
 && apt-get install -y --no-install-recommends \
      libc6:i386 libstdc++5:i386 libstdc++6:i386 lib32gcc-s1 tini netcat-openbsd ca-certificates \
 && rm -rf /var/lib/apt/lists/* \
 && (userdel -r ubuntu 2>/dev/null || true) && groupadd -g 1000 cod2 && useradd -u 1000 -g cod2 -d /config -s /usr/sbin/nologin cod2 \
 && mkdir -p /opt/cod2 /opt/defaults /data/main /config \
 && chown cod2:cod2 /config

COPY --from=build /src/zk/cod2_lnxded       /opt/cod2/cod2_lnxded
COPY --from=build /src/zk/code/bin/libcod2.so /opt/cod2/libcod2.so
COPY config/server.cfg                       /opt/defaults/server.cfg
COPY docker/entrypoint.sh docker/healthcheck.sh /usr/local/bin/
RUN chmod 0755 /opt/cod2/cod2_lnxded /usr/local/bin/entrypoint.sh /usr/local/bin/healthcheck.sh \
 && chmod 0644 /opt/cod2/libcod2.so

USER cod2
WORKDIR /opt/cod2
EXPOSE 28960/udp 28961/udp 28962/udp
VOLUME ["/config"]
HEALTHCHECK --interval=30s --timeout=5s --start-period=60s --retries=3 \
  CMD ["/usr/local/bin/healthcheck.sh"]
ENTRYPOINT ["/usr/bin/tini", "--", "/usr/local/bin/entrypoint.sh"]
