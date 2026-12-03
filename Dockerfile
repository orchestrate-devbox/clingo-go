# Build the upstream C++ library and link it directly into the Go application.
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
COPY src/cmd ./src/cmd
COPY examples ./examples
RUN go test -count=1 -v ./... && go vet ./... && go test -count=1 -v -tags clingo ./... && go vet -tags clingo ./... \
    && go build -tags clingo -o /out/generate ./src/cmd/generate
# Retain upstream copyright and license notices for distributed binaries.
RUN mkdir -p /out/licenses && find /tmp/clingo -maxdepth 3 -iname 'LICENSE*' -type f \
    -exec sh -c 'for f do cp "$f" "/out/licenses/$(echo "$f" | sed "s|/tmp/clingo/||;s|/|_|g")"; done' sh {} +

FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y --no-install-recommends libstdc++6 libgcc-s1 \
    && rm -rf /var/lib/apt/lists/*
COPY --from=build /opt/clingo/lib/ /opt/clingo/lib/
COPY --from=build /out/generate /usr/local/bin/generate
COPY --from=build /out/licenses/ /usr/share/doc/generation-engine/clingo/
COPY LICENSE /usr/share/doc/generation-engine/LICENSE
COPY licenses/Clingo-MIT.txt /usr/share/doc/generation-engine/clingo/upstream-MIT.txt
COPY --from=build /app/examples /examples
ENV LD_LIBRARY_PATH=/opt/clingo/lib
USER 65532:65532
ENTRYPOINT ["/usr/local/bin/generate"]
CMD ["/examples/computers/catalog.lp","/examples/computers/rules.lp","/examples/computers/request.lp"]
