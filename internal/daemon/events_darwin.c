//go:build cgo

#include <CoreServices/CoreServices.h>
#include <dispatch/dispatch.h>
#include "_cgo_export.h"

struct grove_stream {
    FSEventStreamRef stream;
    dispatch_queue_t queue;
};

static void receive_events(ConstFSEventStreamRef stream, void *info, size_t count,
                           void *paths, const FSEventStreamEventFlags flags[],
                           const FSEventStreamEventId ids[]) {
    uint32_t combined = 0;
    for (size_t i = 0; i < count; i++) combined |= flags[i];
    if (count) groveEvents((uintptr_t)info, combined);
}

static void drain(void *unused) {}

void grove_close(struct grove_stream *watch) {
    FSEventStreamStop(watch->stream);
    FSEventStreamInvalidate(watch->stream);
    // Finish callbacks already dispatched before Go releases their handle.
    dispatch_sync_f(watch->queue, NULL, drain);
    FSEventStreamRelease(watch->stream);
    dispatch_release(watch->queue);
    free(watch);
}

struct grove_stream *grove_open(const char *root, uintptr_t handle) {
    CFStringRef path = CFStringCreateWithFileSystemRepresentation(NULL, root);
    if (!path) return NULL;
    CFArrayRef paths = CFArrayCreate(NULL, (const void **)&path, 1, &kCFTypeArrayCallBacks);
    CFRelease(path);
    if (!paths) return NULL;

    FSEventStreamContext context = { .info = (void *)handle };
    FSEventStreamRef stream = FSEventStreamCreate(NULL, receive_events, &context, paths,
        kFSEventStreamEventIdSinceNow, 0.1, kFSEventStreamCreateFlagWatchRoot |
        kFSEventStreamCreateFlagFileEvents | kFSEventStreamCreateFlagIgnoreSelf);
    CFRelease(paths);
    if (!stream) return NULL;

    struct grove_stream *watch = calloc(1, sizeof(*watch));
    if (watch && (watch->queue = dispatch_queue_create("com.torfstack.grove.watch", DISPATCH_QUEUE_SERIAL))) {
        watch->stream = stream;
        FSEventStreamSetDispatchQueue(stream, watch->queue);
        if (FSEventStreamStart(stream)) return watch;
        FSEventStreamInvalidate(stream);
        dispatch_release(watch->queue);
    }
    FSEventStreamRelease(stream);
    free(watch);
    return NULL;
}
