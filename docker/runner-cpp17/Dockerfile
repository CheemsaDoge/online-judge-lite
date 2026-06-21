FROM gcc:14-bookworm

RUN apt-get update && \
    apt-get install -y --no-install-recommends coreutils bash && \
    rm -rf /var/lib/apt/lists/*

WORKDIR /work
CMD ["sh", "-lc", "g++ --version"]

