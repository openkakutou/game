# Android build toolchain for the native game (backlog item 093): Go, the
# Android SDK and NDK, Gradle, and SDL2 + SDL2_mixer built for every ABI the
# APK ships. Follows Ikemen GO's Android build (build/docker/android/Dockerfile
# @ 54d4148a: Go c-shared libmain.so loaded by SDL's Java activity), with
# Gradle installed here instead of a cloned wrapper project.
FROM golang:1.26-bookworm

ARG ANDROID_CMDLINE_TOOLS=11076708
ARG ANDROID_PLATFORM=android-34
ARG ANDROID_BUILD_TOOLS=34.0.0
ARG ANDROID_NDK=27.2.12479018
ARG GRADLE_VERSION=8.7
ARG SDL2_VERSION=2.30.9
ARG SDL2_MIXER_VERSION=2.8.0
ARG SDL2_MIXER_SHA256=1cfb34c87b26dbdbc7afd68c4f545c0116ab5f90bbfecc5aebe2a9cb4bb31549

RUN apt-get update && apt-get install -y --no-install-recommends \
      openjdk-17-jdk-headless unzip zip cmake ninja-build pkg-config ca-certificates curl file \
    && rm -rf /var/lib/apt/lists/*

ENV ANDROID_HOME=/opt/android-sdk ANDROID_SDK_ROOT=/opt/android-sdk
RUN mkdir -p $ANDROID_HOME/cmdline-tools \
    && curl -fsSL -o /tmp/tools.zip https://dl.google.com/android/repository/commandlinetools-linux-${ANDROID_CMDLINE_TOOLS}_latest.zip \
    && unzip -q /tmp/tools.zip -d $ANDROID_HOME/cmdline-tools && mv $ANDROID_HOME/cmdline-tools/cmdline-tools $ANDROID_HOME/cmdline-tools/latest \
    && rm /tmp/tools.zip \
    && yes | $ANDROID_HOME/cmdline-tools/latest/bin/sdkmanager --licenses >/dev/null \
    && $ANDROID_HOME/cmdline-tools/latest/bin/sdkmanager "platform-tools" "platforms;${ANDROID_PLATFORM}" "build-tools;${ANDROID_BUILD_TOOLS}" "ndk;${ANDROID_NDK}" >/dev/null
ENV ANDROID_NDK_HOME=/opt/android-sdk/ndk/${ANDROID_NDK} \
    PATH=/opt/gradle/bin:/opt/android-sdk/platform-tools:/opt/android-sdk/cmdline-tools/latest/bin:${PATH}

RUN curl -fsSL -o /tmp/gradle.zip https://services.gradle.org/distributions/gradle-${GRADLE_VERSION}-bin.zip \
    && unzip -q /tmp/gradle.zip -d /opt && mv /opt/gradle-${GRADLE_VERSION} /opt/gradle && rm /tmp/gradle.zip

# SDL2 and SDL2_mixer sources; the Java half of SDL (org.libsdl.app) is taken
# from /opt/sdl2-src by the Gradle project, so it is never copied into the repo.
RUN curl -fsSL https://github.com/libsdl-org/SDL/releases/download/release-${SDL2_VERSION}/SDL2-${SDL2_VERSION}.tar.gz | tar -xz -C /opt \
    && mv /opt/SDL2-${SDL2_VERSION} /opt/sdl2-src \
    && curl -fsSL -o /tmp/mixer.tgz https://github.com/libsdl-org/SDL_mixer/releases/download/release-${SDL2_MIXER_VERSION}/SDL2_mixer-${SDL2_MIXER_VERSION}.tar.gz \
    && echo "${SDL2_MIXER_SHA256}  /tmp/mixer.tgz" | sha256sum -c - \
    && tar -xzf /tmp/mixer.tgz -C /opt && mv /opt/SDL2_mixer-${SDL2_MIXER_VERSION} /opt/sdl2-mixer-src && rm /tmp/mixer.tgz

# One shared SDL2 and SDL2_mixer per ABI, installed with their pkg-config
# files under /opt/android-deps/<abi>: arm64-v8a for devices, x86_64 for the
# emulator. SDL2_mixer keeps only its built-in decoders (Ogg Vorbis through
# stb_vorbis, MP3 through minimp3, WAV), as the desktop builds use.
COPY build-deps.sh /opt/build-deps.sh
RUN for abi in arm64-v8a x86_64; do bash /opt/build-deps.sh $abi; done

ENV GOFLAGS=-buildvcs=false GOTOOLCHAIN=auto
WORKDIR /src/native
