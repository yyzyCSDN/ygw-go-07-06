# Container verification

The image retains the complete Go 1.23 toolchain and downloads module
dependencies during the image build. Build the native validation image with
`docker build -f benzhi.Dockerfile -t ygw-go-07-06 .`, then run the suite with
`docker run --rm ygw-go-07-06 go test ./...`. For an interactive model session,
use `docker run --rm -it ygw-go-07-06 bash`. The build script performs the
required amd64/arm64 buildx check when a multi-platform builder is available.
