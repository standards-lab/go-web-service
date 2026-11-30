# Loki, the observability profile's log backend.
# See compose/README.md
FROM grafana/loki:3.7.11

COPY loki.yaml /etc/loki/loki.yaml

CMD ["-config.file=/etc/loki/loki.yaml"]
