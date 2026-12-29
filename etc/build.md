## Compilation

Prerequisites:

* [mise](https://mise.jdx.dev), which installs Go, Node, Zig, golangci-lint and Hugo
* C Compiler (Xcode Command Line Tools / GCC)
* Git
* Docker (only for tests and the image)

Get the source code:

    git clone https://github.com/davidkuridza/yarr.git
    cd yarr

Install the tools:

    mise trust
    mise install

Compile:

    # create cli for the host OS/architecture
    mise run build                  # out/yarr

    # create cli for another OS/architecture, in out/<os>_<arch>/
    mise run build:linux_amd64
    mise run build:linux_arm64
    mise run build:linux_armv7
    mise run build:windows_amd64
    mise run build:windows_arm64

    # macOS only
    mise run build:darwin_amd64
    mise run build:darwin_arm64

    # ... or build a docker image
    docker build -t yarr -f etc/Dockerfile .

## Development

    mise run serve                  # run from source on 127.0.0.1:7071
    mise run check                  # type-check the UI and vet Go code
    mise run lint                   # run golangci-lint
    mise run test                   # run tests (needs Docker)
    mise run docs                   # build the documentation site into doc/public
