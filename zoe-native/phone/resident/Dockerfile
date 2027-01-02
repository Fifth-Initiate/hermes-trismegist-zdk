FROM debian:trixie-20261218@sha256:db311a288aef4e4e0a3c2c1de9a948150774c7a16ac449fc117c899faff8902c
ARG HERMES_COMMIT
ENV DEBIAN_FRONTEND=noninteractive
RUN useradd -m -s /bin/bash hermes && mkdir -p /etc/sudoers.d && printf 'hermes ALL=(ALL) NOPASSWD:ALL\n' > /etc/sudoers.d/hermes-build && chmod 440 /etc/sudoers.d/hermes-build
COPY guest-install.sh /usr/local/sbin/hermes-guest-install
RUN chmod 755 /usr/local/sbin/hermes-guest-install && /usr/local/sbin/hermes-guest-install "$HERMES_COMMIT" && rm -f /etc/sudoers.d/hermes-build
RUN apt-get clean && rm -rf /var/lib/apt/lists/* /root/.cache /home/hermes/.cache/go-build
COPY resident/entrypoint.sh /usr/local/bin/hermes-resident
RUN chmod 755 /usr/local/bin/hermes-resident && mkdir -p /resident
ENV HOME=/home/hermes
WORKDIR /home/hermes
ENTRYPOINT ["/usr/local/bin/hermes-resident"]
