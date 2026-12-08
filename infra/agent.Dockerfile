FROM docker:28.4.0-cli AS docker_cli

FROM jenkins/inbound-agent:jdk21
USER root
COPY --from=docker_cli /usr/local/bin/docker /usr/local/bin/docker
COPY --from=docker_cli /usr/local/libexec/docker/cli-plugins/docker-buildx /usr/local/libexec/docker/cli-plugins/docker-buildx
RUN apt-get update && apt-get install -y --no-install-recommends \
    python3 python3-venv openssh-client curl \
    && rm -rf /var/lib/apt/lists/* \
    && python3 -m venv /opt/ansible \
    && /opt/ansible/bin/pip install --no-cache-dir ansible-core==2.20.0
ENV PATH="/opt/ansible/bin:${PATH}"
ENV ANSIBLE_COLLECTIONS_PATH=/opt/ansible/collections
COPY requirements.yml /tmp/requirements.yml
RUN ansible-galaxy collection install -r /tmp/requirements.yml -p /opt/ansible/collections
USER jenkins
