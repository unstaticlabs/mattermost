# Puts new server binaries and a new web client on an existing USL image.
# See README.md in this folder.
ARG BASE
FROM ${BASE}
COPY --chown=2000:2000 bin/ /mattermost/bin/
COPY --chown=2000:2000 client/ /mattermost/client/
