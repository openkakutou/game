# Runs an Ikemen GO nightly build without a display: Xvfb and Mesa's software
# OpenGL (docs/differential.md). The libraries are the ones the Linux build
# loads, GTK included (its error dialogs). Build:
#   docker build -t ikemen-record native/differential/record
FROM debian:bookworm-slim
RUN apt-get update \
    && apt-get install -y --no-install-recommends xvfb libgl1 libglx-mesa0 libgl1-mesa-dri libasound2 libpulse0 libgtk-3-0 libopenal1 libglfw3 ca-certificates \
    && rm -rf /var/lib/apt/lists/*
