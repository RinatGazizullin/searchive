FROM alpine:3.21

RUN apk add --no-cache autossh openssh-client

ENV AUTOSSH_GATETIME=0 \
    AUTOSSH_PORT=0 \
    SSH_HOST=se.ifmo.ru \
    SSH_PORT=2222 \
    LOCAL_GRPC_PORT=9090 \
    REMOTE_GRPC_HOST=127.0.0.1 \
    REMOTE_GRPC_PORT=39090 \
    SSH_KEY_PATH=/run/secrets/helios_tunnel_key \
    KNOWN_HOSTS_PATH=/run/secrets/known_hosts

ENTRYPOINT ["/bin/sh", "-eu", "-c", "cp \"$SSH_KEY_PATH\" /tmp/id_tunnel && chmod 600 /tmp/id_tunnel && exec autossh -M 0 -N -o ServerAliveInterval=30 -o ServerAliveCountMax=3 -o ExitOnForwardFailure=yes -o StrictHostKeyChecking=yes -o UserKnownHostsFile=\"$KNOWN_HOSTS_PATH\" -i /tmp/id_tunnel -p \"$SSH_PORT\" -L \"0.0.0.0:${LOCAL_GRPC_PORT}:${REMOTE_GRPC_HOST}:${REMOTE_GRPC_PORT}\" \"${SSH_USER}@${SSH_HOST}\""]
