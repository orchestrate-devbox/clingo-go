# Build the upstream C++ library and test the Go bindings.
FROM golang:1.25-bookworm AS build
ARG CLINGO_VERSION=5.8.0
RUN apt-get update && apt-get install -y --no-install-recommends \
    cmake g++ git make bison re2c ca-certificates \
    && rm -rf /var/lib/apt/lists/*
RUN git clone --depth 1 --recurse-submodules --shallow-submodules \
    --branch "v${CLINGO_VERSION}" https://github.com/potassco/clingo.git /tmp/clingo \
    && cmake -S /tmp/clingo -B /tmp/clingo/build \
    -DCMAKE_BUILD_TYPE=Release -DCMAKE_INSTALL_PREFIX=/opt/clingo \
    -DCMAKE_INSTALL_LIBDIR=lib -DCLINGO_BUILD_SHARED=ON \
    -DCLINGO_BUILD_WITH_PYTHON=OFF -DCLINGO_BUILD_WITH_LUA=OFF \
    -DCLINGO_BUILD_TESTS=OFF \
    && cmake --build /tmp/clingo/build --parallel 2 \
    && cmake --install /tmp/clingo/build
ENV CGO_ENABLED=1 CGO_CFLAGS="-I/opt/clingo/include" CGO_LDFLAGS="-L/opt/clingo/lib" LD_LIBRARY_PATH="/opt/clingo/lib"
WORKDIR /app
COPY go.mod ./
COPY src/clingo ./src/clingo
COPY LICENSE ./LICENSE
COPY licenses ./licenses
RUN go test -count=1 -v ./... && go vet ./... && go test -count=1 -v -tags clingo ./... && go vet -tags clingo ./...
