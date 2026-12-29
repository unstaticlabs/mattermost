# Build the image without GitHub Actions

Use this procedure only when the "USL image" workflow cannot run. On
2026-12-29, GitHub answered "Actions has been disabled for this repository",
also after the API enabled Actions.

The procedure replaces only the server binaries and the web client of the
image in production. Use it only when the USL commits after that image change
nothing else. If the upstream version, the templates, the plugins, the
translations of the server, or `server/build/Dockerfile` change, you need the
complete build of `.github/workflows/usl-image.yml`.

You need Go, Docker, the Node version of `.nvmrc`, and access to the tailnet.

1. Commit and push your change to `usl/v<version>`. Check out that commit.
2. Install the web dependencies. The variable stops a build of `sharp` that
   fails on a Mac with a local libvips.

   ```sh
   (cd webapp && SHARP_IGNORE_GLOBAL_LIBVIPS=1 npm ci)
   ```

3. Build for amd64.

   ```sh
   export FIPS_ENABLED=false BUILD_NUMBER="usl-local-$(git rev-parse --short=8 HEAD)"
   make -C webapp dist
   make -C server build-linux-amd64
   ```

4. Make the image. `BASE` is the image that production runs now, with its
   digest.

   ```sh
   out=$(mktemp -d)
   mkdir "$out/bin" "$out/client"
   cp server/bin/linux_amd64/mattermost server/bin/linux_amd64/mmctl "$out/bin/"
   cp -RL webapp/channels/dist/. "$out/client/"
   image=nexus-docker.ts.unstaticlabs.com/unstaticlabs/mattermost-team-edition:sha-$(git rev-parse --short=7 HEAD)
   docker buildx build --platform linux/amd64 --provenance=false --load \
     --build-arg BASE="$BASE" -f usl/local-build/Dockerfile -t "$image" "$out"
   ```

5. Run the image with a test database, and do the checks in
   [`features.md`](../features.md).
6. Push the image with `docker push "$image"`. Use the tailnet address. The
   public push address refuses a large layer with the error 413.
7. In gitops, pin `nexus-docker.creators-cloud.com/unstaticlabs/mattermost-team-edition`
   with the tag and the digest.
