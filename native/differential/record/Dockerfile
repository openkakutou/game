# Runs an Ikemen GO build without a display: Xvfb and Mesa's software
# OpenGL (docs/differential.md). The libraries are the ones the Linux builds
# load, GTK included (its error dialogs); libxss1, libgbm1 and libdecor-0-0 are
# v1.0.0's. nodraw.so is loaded before them (nodraw.c). Build:
#   docker build -t ikemen-record native/differential/record
# nodraw.c is the one of the engine's recorder.
FROM debian:bookworm-slim AS nodraw
RUN apt-get update \
    && apt-get install -y --no-install-recommends gcc libc6-dev \
    && rm -rf /var/lib/apt/lists/*
COPY nodraw.c /nodraw.c
RUN gcc -shared -fPIC -O2 -o /nodraw.so /nodraw.c -ldl

FROM debian:bookworm-slim
RUN apt-get update \
    && apt-get install -y --no-install-recommends xvfb libgl1 libglx-mesa0 libgl1-mesa-dri libasound2 libpulse0 libgtk-3-0 libopenal1 libglfw3 libxss1 libgbm1 libdecor-0-0 ca-certificates \
    && rm -rf /var/lib/apt/lists/*
COPY --from=nodraw /nodraw.so /usr/local/lib/nodraw.so
