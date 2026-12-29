// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {uploadFile, UPLOAD_CHUNK_SIZE} from 'actions/file_actions';

import testConfigureStore from 'tests/test_store';

jest.mock('selectors/general', () => ({
    ...jest.requireActual('selectors/general'),
    getConnectionId: jest.fn(() => ''),
}));

jest.mock('utils/utils', () => ({
    ...jest.requireActual('utils/utils'),
    localizeMessage: jest.fn((descriptor: {id: string; defaultMessage: string}) => descriptor.defaultMessage || descriptor.id),
}));

class MockXMLHttpRequest {
    status = 0;
    readyState = 0;
    response = '';
    upload: {onprogress?: (event: ProgressEvent) => void} = {};
    onload: (() => void) | null = null;
    onerror: (() => void) | null = null;
    open = jest.fn();
    setRequestHeader = jest.fn();
    send = jest.fn();
}

describe('actions/file_actions', () => {
    describe('uploadFile', () => {
        const originalXHR = window.XMLHttpRequest;
        let mockXhr: MockXMLHttpRequest;

        beforeEach(() => {
            mockXhr = new MockXMLHttpRequest();
            window.XMLHttpRequest = jest.fn(() => mockXhr) as unknown as typeof XMLHttpRequest;
        });

        afterEach(() => {
            window.XMLHttpRequest = originalXHR;
        });

        function startUpload(onError: jest.Mock) {
            const store = testConfigureStore();
            store.dispatch(uploadFile({
                file: new File(['data'], 'secret.tdf'),
                name: 'secret.tdf',
                type: 'application/octet-stream',
                rootId: 'root1',
                channelId: 'channel1',
                clientId: 'client1',
                onProgress: jest.fn(),
                onSuccess: jest.fn(),
                onError,
            }));
        }

        test('suppresses the inline error on plugin rejection by passing an empty message', () => {
            const onError = jest.fn();
            startUpload(onError);

            mockXhr.status = 400;
            mockXhr.readyState = 4;
            mockXhr.response = JSON.stringify({
                id: 'app.upload.run_plugins_hook.rejected',
                message: 'Unable to upload the file. File rejected by plugin. blocked by policy',
            });
            mockXhr.onload!();

            expect(onError).toHaveBeenCalledWith('', 'client1', 'channel1', 'root1');
        });

        test('passes the original error message for non-plugin upload failures', () => {
            const onError = jest.fn();
            startUpload(onError);

            mockXhr.status = 400;
            mockXhr.readyState = 4;
            mockXhr.response = JSON.stringify({
                id: 'api.file.upload_file.too_large.app_error',
                message: 'File is too large',
            });
            mockXhr.onload!();

            expect(onError).toHaveBeenCalledWith('File is too large', 'client1', 'channel1', 'root1');
        });

        describe('files above the chunk size', () => {
            const size = (2 * UPLOAD_CHUNK_SIZE) + 10;

            function startLargeUpload(isBookmark = false) {
                const callbacks = {onProgress: jest.fn(), onSuccess: jest.fn(), onError: jest.fn()};
                const file = new File(['data'], 'video.mp4');
                Object.defineProperty(file, 'size', {value: size});
                file.slice = jest.fn((start, end) => `${start}-${end}` as unknown as Blob);
                testConfigureStore().dispatch(uploadFile({
                    file,
                    name: 'video.mp4',
                    type: 'video/mp4',
                    rootId: 'root1',
                    channelId: 'channel1',
                    clientId: 'client1',
                    ...callbacks,
                }, isBookmark));
                return callbacks;
            }

            function respond(status: number, body?: unknown) {
                mockXhr.status = status;
                mockXhr.readyState = 4;
                mockXhr.response = body ? JSON.stringify(body) : '';
                mockXhr.onload!();
            }

            test('creates a session, sends each chunk in order, and reports one file', () => {
                const {onProgress, onSuccess, onError} = startLargeUpload();
                expect(mockXhr.open.mock.calls[0][1]).toMatch(/\/api\/v4\/uploads$/);
                expect(JSON.parse(mockXhr.send.mock.calls[0][0])).toEqual({channel_id: 'channel1', filename: 'video.mp4', file_size: size});

                respond(201, {id: 'upload1'});
                respond(204);
                mockXhr.upload.onprogress!({loaded: 5, total: UPLOAD_CHUNK_SIZE} as ProgressEvent);
                expect(onProgress).toHaveBeenLastCalledWith(expect.objectContaining({percent: 50}));
                respond(204);
                expect(onSuccess).not.toHaveBeenCalled();
                respond(200, {id: 'file1', name: 'video.mp4'});

                expect(mockXhr.open).toHaveBeenCalledTimes(4);
                expect(mockXhr.open.mock.calls[3][1]).toMatch(/\/api\/v4\/uploads\/upload1$/);
                expect(mockXhr.send.mock.calls.slice(1).map((c) => c[0])).toEqual([
                    `0-${UPLOAD_CHUNK_SIZE}`,
                    `${UPLOAD_CHUNK_SIZE}-${2 * UPLOAD_CHUNK_SIZE}`,
                    `${2 * UPLOAD_CHUNK_SIZE}-${3 * UPLOAD_CHUNK_SIZE}`,
                ]);
                expect(onSuccess).toHaveBeenCalledTimes(1);
                expect(onSuccess).toHaveBeenCalledWith({file_infos: [{id: 'file1', name: 'video.mp4'}], client_ids: ['client1']}, 'channel1', 'root1');
                expect(onError).not.toHaveBeenCalled();
            });

            test('stops and reports the error when a chunk fails', () => {
                const {onSuccess, onError} = startLargeUpload();
                respond(201, {id: 'upload1'});
                respond(500, {id: 'some.error', message: 'Broken'});

                expect(mockXhr.send).toHaveBeenCalledTimes(2);
                expect(onSuccess).not.toHaveBeenCalled();
                expect(onError).toHaveBeenCalledWith('Broken', 'client1', 'channel1', 'root1');
            });

            test('keeps the single request for a bookmark', () => {
                startLargeUpload(true);
                expect(mockXhr.open.mock.calls[0][1]).toMatch(/\/files\?bookmark=true$/);
            });
        });
    });
});
