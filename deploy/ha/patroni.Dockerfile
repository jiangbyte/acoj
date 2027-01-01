FROM postgres:19.0
RUN apt-get update \
 && apt-get install -y --no-install-recommends patroni python3-psycopg2 python3-etcd \
 && rm -rf /var/lib/apt/lists/*
COPY patroni.yml /etc/patroni.yml
USER postgres
ENTRYPOINT ["/usr/bin/patroni", "/etc/patroni.yml"]
