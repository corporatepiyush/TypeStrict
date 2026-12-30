# TypeStrict on Ubuntu 26.04, holding only what compiling and running a program needs: the
# compiler, Go 1.27.5 cut down to what its output is built with, and TypeScript 7.1.2's checker,
# which is a single native program. No Node and no C compiler.
#
#   docker build --load -t typestrict .
#   docker run --rm -v "$PWD":/work -v typestrict-cache:/root/.cache typestrict run hello.ts
#
# The first run compiles Go's standard library, which takes a while; the cache volume keeps it.

FROM ubuntu:26.04 AS build
ARG TARGETARCH
ARG GO_SHA256_amd64=174b28eaedab04ef98bf14ee72d24122d14f66fcde618c76028b61d9f88fff91
ARG GO_SHA256_arm64=6646f0fca41f88090aef3ebbfc2b93a80b33c329f16f8a140302809eea0ebbdb
ARG TSC_SHA512_amd64=2d2bff26d3793961426e9b51381525aa019a605d5fee817c8c30afad988621440965911f09623a40f5735772ffa3c6add0f6af3d2ceb8d585f50f76926f83472
ARG TSC_SHA512_arm64=cead246047890b6dc37e01aa87c9aec4e2440213716d6a6c1e98f3d6249ec7bb0eee65f9b4666c2cf9881903bb22424f41834bc524115f8147a6f1f4f78b93d7
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates curl

# Go and the checker, each from its publisher and each checked against its published sum
RUN set -e; eval "go_sum=\$GO_SHA256_$TARGETARCH tsc_sum=\$TSC_SHA512_$TARGETARCH"; \
	curl -fsSL -o /tmp/go.tgz "https://go.dev/dl/go1.27.5.linux-$TARGETARCH.tar.gz"; \
	echo "$go_sum  /tmp/go.tgz" | sha256sum -c -; \
	tar -C /usr/local -xzf /tmp/go.tgz; \
	arch=$TARGETARCH; [ "$arch" = amd64 ] && arch=x64; \
	curl -fsSL -o /tmp/tsc.tgz "https://registry.npmjs.org/@typescript/typescript-linux-$arch/-/typescript-linux-$arch-7.1.2.tgz"; \
	echo "$tsc_sum  /tmp/tsc.tgz" | sha512sum -c -; \
	mkdir /tsc; tar -C /tsc --strip-components=1 -xzf /tmp/tsc.tgz

ENV PATH=/usr/local/go/bin:$PATH CGO_ENABLED=0 GOTOOLCHAIN=local
WORKDIR /src/lang
COPY lang/go.mod .
COPY lang/compiler compiler
COPY lang/refine refine
COPY lang/rt rt
COPY lang/prelude prelude
RUN go build -trimpath -ldflags="-s -w" -o /out/langc ./compiler

# The cut-down Go: the command, the tools a build runs, `pprof` for `langc profile`, and the
# sources of the packages a compiled program imports.
RUN set -e; from=/usr/local/go; to=/out/go; tools=pkg/tool/linux_$TARGETARCH; \
	mkdir -p $to/bin $to/$tools $to/pkg $to/lib $to/src/vendor; \
	cp $from/VERSION $from/go.env $to/; \
	cp $from/bin/go $to/bin/; \
	for t in asm compile link preprofile; do cp $from/$tools/$t $to/$tools/; done; \
	go build -trimpath -ldflags="-s -w" -o $to/$tools/pprof cmd/pprof; \
	cp -r $from/pkg/include $to/pkg/; \
	cp -r $from/lib/time $to/lib/; \
	mkdir -p $to/src/runtime/cgo; cp $from/src/runtime/cgo/*.h $to/src/runtime/cgo/; \
	cp $from/src/go.mod $to/src/; \
	cp $from/src/vendor/modules.txt $to/src/vendor/; \
	go list -deps -f '{{if .Standard}}{{.Dir}}{{end}}' ./rt > /tmp/needed; \
	while read -r dir; do \
		[ -n "$dir" ] || continue; \
		mkdir -p "$to${dir#$from}"; \
		find "$dir" -maxdepth 1 -type f ! -name '*_test.go' -exec cp -t "$to${dir#$from}" {} +; \
	done < /tmp/needed

FROM ubuntu:26.04
# O1: install root CA certificates for HTTPS fetch() and run as a non-root user
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates \
	&& rm -rf /var/lib/apt/lists/* \
	&& useradd -m -u 10001 typestrict \
	&& mkdir -p /work /home/typestrict/.cache \
	&& chown -R typestrict:typestrict /work /home/typestrict
COPY --from=build /out/go /usr/local/go
COPY --from=build /out/langc /usr/local/bin/langc
COPY --from=build /tsc/lib /opt/typestrict/tsc
COPY lang/go.mod /opt/typestrict/lang/
COPY lang/rt /opt/typestrict/lang/rt
COPY lang/prelude /opt/typestrict/lang/prelude
# there is no C compiler here and programs need none: each is one static binary
ENV PATH=/usr/local/go/bin:$PATH CGO_ENABLED=0 GOTOOLCHAIN=local \
	LANG_ROOT=/opt/typestrict/lang TSC=/opt/typestrict/tsc/tsc

# the image is only good if it can compile, run and profile a program
RUN set -e; export GOCACHE=/tmp/cache; cd /tmp; \
	printf 'export const main: Main = print("ok");\n' > hello.ts; \
	test "$(langc run hello.ts)" = ok; \
	langc profile hello.ts > /dev/null; \
	rm -rf /tmp/* /opt/typestrict/lang/.build

USER typestrict
WORKDIR /work
ENTRYPOINT ["langc"]
