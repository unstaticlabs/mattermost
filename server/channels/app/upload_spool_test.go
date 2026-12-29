// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package app

import (
	"bytes"
	"errors"
	"io"
	"os"
	"testing"
	"testing/iotest"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/mattermost/mattermost/server/public/shared/request"
	"github.com/mattermost/mattermost/server/v8/channels/testlib"
)

func TestWriteUploadSpool(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir())
	us := &model.UploadSession{Id: model.NewId(), FileSize: 10}

	n, appErr := writeUploadSpool(us, bytes.NewReader([]byte("01234")))
	require.Nil(t, appErr)
	require.EqualValues(t, 5, n)
	us.FileOffset = 5

	// A broken request reports what it wrote.
	n, appErr = writeUploadSpool(us, io.MultiReader(bytes.NewReader([]byte("xx")), iotest.ErrReader(errors.New("broken"))))
	require.NotNil(t, appErr)
	require.EqualValues(t, 2, n)

	// The offset did not move, so the next request replaces that data.
	n, appErr = writeUploadSpool(us, bytes.NewReader([]byte("56789")))
	require.Nil(t, appErr)
	require.EqualValues(t, 5, n)
	data, err := os.ReadFile(uploadSpoolPath(us))
	require.NoError(t, err)
	require.Equal(t, "0123456789", string(data))

	// A lost spool file gives an error, not a file with a hole.
	require.NoError(t, os.Remove(uploadSpoolPath(us)))
	_, appErr = writeUploadSpool(us, bytes.NewReader([]byte("56789")))
	require.NotNil(t, appErr)
	require.NoFileExists(t, uploadSpoolPath(us))
}

func TestRemoveOldUploadSpools(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir())
	oldSession, newSession := &model.UploadSession{Id: model.NewId()}, &model.UploadSession{Id: model.NewId()}
	for _, us := range []*model.UploadSession{oldSession, newSession} {
		require.NoError(t, os.WriteFile(uploadSpoolPath(us), []byte("x"), 0600))
	}
	old := time.Now().Add(-uploadSpoolMaxAge - time.Hour)
	require.NoError(t, os.Chtimes(uploadSpoolPath(oldSession), old, old))

	removeOldUploadSpools(request.TestContext(t))
	require.NoFileExists(t, uploadSpoolPath(oldSession))
	require.FileExists(t, uploadSpoolPath(newSession))
}

func TestUploadDataSpool(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir())
	th := Setup(t).InitBasic(t)
	// Only the driver name changes. The test server keeps its local file store.
	th.App.UpdateConfig(func(cfg *model.Config) { *cfg.FileSettings.DriverName = model.ImageDriverS3 })

	data := testlib.PseudoRandomBytes(8 * 1024 * 1024)
	us, appErr := th.App.CreateUploadSession(th.Context, &model.UploadSession{
		Id: model.NewId(), Type: model.UploadTypeAttachment, UserId: th.BasicUser.Id,
		ChannelId: th.BasicChannel.Id, Filename: "upload.bin", FileSize: int64(len(data)),
	})
	require.Nil(t, appErr)

	info, appErr := th.App.UploadData(th.Context, us, bytes.NewReader(data[:3<<20]))
	require.Nil(t, appErr)
	require.Nil(t, info)
	exists, appErr := th.App.FileExists(us.Path)
	require.Nil(t, appErr)
	require.False(t, exists, "the store must not see an incomplete file")

	info, appErr = th.App.UploadData(th.Context, us, bytes.NewReader(data[3<<20:]))
	require.Nil(t, appErr)
	require.EqualValues(t, len(data), info.Size)
	stored, appErr := th.App.ReadFile(us.Path)
	require.Nil(t, appErr)
	require.Equal(t, data, stored)
	require.NoFileExists(t, uploadSpoolPath(us))
}
