FROM scratch
COPY demo /demo
USER 10001:10001
ENTRYPOINT ["/demo"]
