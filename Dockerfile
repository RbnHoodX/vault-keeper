FROM golang:1.22-bookworm
WORKDIR /app
RUN apt-get update && apt-get install -y git curl patch python3 python3-pip \
    && rm -rf /var/lib/apt/lists/*
RUN pip3 install --no-cache-dir --break-system-packages pytest pytest-timeout
COPY . .
