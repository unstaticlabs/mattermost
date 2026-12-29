// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package app

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/mattermost/mattermost/server/public/shared/mlog"
	"github.com/mattermost/mattermost/server/public/shared/request"
)

// USL: the S3 backend appends with a multipart upload that copies from two
// objects. MEGA S4 refuses that, and it also refuses a mix of copied and
// uploaded parts, so it has no way to append. Attachments that go to S3 collect
// in a local spool file, and one normal upload sends the complete file.
//
// The spool file is local, so all requests of one upload must reach the same
// server. This deployment has one server.

const (
	uploadSpoolPrefix = "mattermost-upload-"
	uploadSpoolMaxAge = 24 * time.Hour

	// maxInMemoryFileSize is the largest file that the server reads for text
	// extraction or for an image preview. Both can hold the file in memory.
	maxInMemoryFileSize = 90 * 1024 * 1024
)

func (a *App) usesUploadSpool(us *model.UploadSession) bool {
	return us.Type == model.UploadTypeAttachment && *a.Config().FileSettings.DriverName == model.ImageDriverS3
}

func uploadSpoolPath(us *model.UploadSession) string {
	return filepath.Join(os.TempDir(), uploadSpoolPrefix+us.Id)
}

// writeUploadSpool writes rd to the spool file at the offset of the session. It
// returns the written bytes also when it fails, so the client can resume.
func writeUploadSpool(us *model.UploadSession, rd io.Reader) (written int64, appErr *model.AppError) {
	fail := func(err error) *model.AppError {
		return model.NewAppError("writeUploadSpool", "api.file.write_file.app_error", nil, "", http.StatusInternalServerError).Wrap(err)
	}

	flags := os.O_WRONLY
	if us.FileOffset == 0 {
		flags |= os.O_CREATE
	}
	f, err := os.OpenFile(uploadSpoolPath(us), flags, 0600)
	if err != nil {
		return 0, fail(err)
	}
	defer func() {
		if err := f.Close(); err != nil && appErr == nil {
			written, appErr = 0, fail(err)
		}
	}()

	info, err := f.Stat()
	if err != nil {
		return 0, fail(err)
	}
	if info.Size() < us.FileOffset {
		return 0, fail(io.ErrUnexpectedEOF)
	}
	// Remove data that an earlier request wrote but did not record.
	if err = f.Truncate(us.FileOffset); err != nil {
		return 0, fail(err)
	}
	if _, err = f.Seek(us.FileOffset, io.SeekStart); err != nil {
		return 0, fail(err)
	}

	written, err = io.Copy(f, rd)
	if err != nil {
		return written, fail(err)
	}
	return written, nil
}

// flushUploadSpool sends the complete spool file to the file store. It keeps the
// spool file when the store fails, so the client can try the last step again.
func (a *App) flushUploadSpool(rctx request.CTX, us *model.UploadSession, path string) *model.AppError {
	f, err := os.Open(uploadSpoolPath(us))
	if err != nil {
		return model.NewAppError("flushUploadSpool", "app.upload.upload_data.read_file.app_error", nil, "", http.StatusInternalServerError).Wrap(err)
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		return model.NewAppError("flushUploadSpool", "app.upload.upload_data.read_file.app_error", nil, "", http.StatusInternalServerError).Wrap(err)
	}
	if info.Size() != us.FileSize {
		return model.NewAppError("flushUploadSpool", "app.upload.upload_data.read_file.app_error", nil, "", http.StatusInternalServerError).Wrap(io.ErrUnexpectedEOF)
	}

	if _, appErr := a.WriteFile(f, path); appErr != nil {
		return appErr
	}
	if err := os.Remove(f.Name()); err != nil {
		rctx.Logger().Warn("Failed to remove the upload spool file", mlog.String("upload_id", us.Id), mlog.Err(err))
	}
	return nil
}

// removeOldUploadSpools removes the spool files of uploads that did not finish.
func removeOldUploadSpools(rctx request.CTX) {
	paths, err := filepath.Glob(filepath.Join(os.TempDir(), uploadSpoolPrefix+"*"))
	if err != nil {
		return
	}
	for _, path := range paths {
		info, err := os.Stat(path)
		if err != nil || time.Since(info.ModTime()) < uploadSpoolMaxAge {
			continue
		}
		if err := os.Remove(path); err != nil {
			rctx.Logger().Warn("Failed to remove an old upload spool file", mlog.String("path", path), mlog.Err(err))
		}
	}
}
