# Multi-stage сборка: release-бинарник в distroless non-root образе.
# Версия Rust совпадает с rust-toolchain.toml; базовые образы — одна ветка Debian (bookworm / debian12),
# чтобы glibc сборки и рантайма совпадали.
FROM rust:1.99.1-slim-bookworm AS build
WORKDIR /src

# Кэш зависимостей: сначала собираем пустой crate с теми же Cargo.toml/Cargo.lock
COPY Cargo.toml Cargo.lock rust-toolchain.toml ./
RUN mkdir src \
    && echo 'fn main() {}' > src/main.rs \
    && echo '' > src/lib.rs \
    && cargo build --release --locked \
    && rm -rf src

COPY src ./src
RUN touch src/main.rs src/lib.rs && cargo build --release --locked

FROM gcr.io/distroless/cc-debian12:nonroot@sha256:9dac0a79194e45a7da0158a9c6da57b217585af0786db3845d1f0ec1a0dd182f
COPY --from=build /src/target/release/calculation-rust /app/calculation-rust
USER nonroot:nonroot
ENV CALC_BIND_ADDR=0.0.0.0:8081
EXPOSE 8081
HEALTHCHECK --interval=10s --timeout=3s --retries=5 CMD ["/app/calculation-rust", "--healthcheck"]
ENTRYPOINT ["/app/calculation-rust"]
