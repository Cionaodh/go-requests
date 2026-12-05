FROM docker:28.4.0-dind
RUN apk add --no-cache openssh-server python3 supervisor \
    && adduser -D -H -u 10001 appuser \
    && passwd -d root
COPY server-entrypoint.sh /usr/local/bin/lab-server
COPY supervisord.conf /etc/lab-supervisord.conf
COPY sshd_config /etc/ssh/lab-sshd_config
RUN sed -i 's/\r$//' /usr/local/bin/lab-server && chmod 755 /usr/local/bin/lab-server
ENTRYPOINT ["/usr/local/bin/lab-server"]
