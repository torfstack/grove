"""Nautilus 4 provider. All filesystem decisions belong to grove-files."""
import json
import time
from collections import OrderedDict

from gi.repository import Gio, GLib, GObject, Nautilus

HELPER = "/usr/lib/grove/grove-files"


def local_path(item):
    location = item.get_location()
    if not location or not location.is_native() or not item.get_uri().startswith("file:///"):
        return None
    path = location.get_path()
    if path:
        try:
            path.encode("utf-8")
        except UnicodeError:
            return None
    return path


def request(payload, callback=None):
    flags = (Gio.SubprocessFlags.STDIN_PIPE | Gio.SubprocessFlags.STDOUT_PIPE
             | Gio.SubprocessFlags.STDERR_SILENCE)
    try:
        process = Gio.Subprocess.new([HELPER], flags)
    except GLib.Error:
        if callback:
            GLib.idle_add(callback, {})
        return

    def stop():
        process.force_exit()
        return False

    timer = GLib.timeout_source_new_seconds(50 if payload.get("shortcut") else 10)
    timer.set_callback(lambda *_: stop())
    timer.attach(None)

    def done(child, result):
        timer.destroy()
        response = {}
        try:
            _, output, _ = child.communicate_utf8_finish(result)
            if child.get_successful() and callback:
                response = json.loads(output)
        except (GLib.Error, ValueError):
            pass
        if callback:
            callback(response)

    process.communicate_utf8_async(json.dumps(payload), None, done)


class Grove(GObject.GObject, Nautilus.InfoProvider, Nautilus.MenuProvider):
    def __init__(self):
        super().__init__()
        self.cache = OrderedDict()
        self.pending = {}
        self.busy = False

    def update_file_info(self, item):
        path = local_path(item)
        if path:
            expiry, badge = self.cache.get(path, (0, None))
            if expiry > time.monotonic():
                if badge:
                    item.add_emblem(badge["icon"])
            else:
                self.pending[path] = item
                if not self.busy:
                    self.busy = True
                    GLib.timeout_add(30, self.flush)
        return Nautilus.OperationResult.COMPLETE

    def flush(self):
        batch = {}
        while self.pending and len(batch) < 512:
            path, item = self.pending.popitem()
            batch[path] = item

        def apply(result):
            for path, item in batch.items():
                self.cache[path] = (time.monotonic() + 10, result.get(path))
                self.cache.move_to_end(path)
                if len(self.cache) > 4096:
                    self.cache.popitem(last=False)
                if path in result and local_path(item) == path:
                    item.invalidate_extension_info()
            if self.pending:
                GLib.idle_add(self.flush)
            else:
                self.busy = False
            return False

        request({"paths": list(batch)}, apply)
        return False

    def get_file_items(self, files):
        if len(files) != 1:
            return []
        path = local_path(files[0])
        _, badge = self.cache.get(path, (0, None))
        if not badge:
            return []
        actions = [("status", "Open Grove status")]
        if badge.get("shortcut"):
            actions.append(("open-shared", "Open shared folder in Google Drive"))
            if badge["canSync"] and not badge.get("sharedWrites"):
                if badge.get("offline"):
                    actions.append(("stop-offline", "Stop syncing shared folder"))
                else:
                    actions.append(("keep-offline", "Keep shared folder offline"))
        if badge["canSync"]:
            actions.append(("sync", "Sync Grove account now"))
        items = []
        for action, text in actions:
            label = f"{text} · {badge['account']} ({badge['status']})"
            menu = Nautilus.MenuItem(name="Grove::" + action, label=label, icon=badge["icon"])
            payload = {"paths": [path], "action": action,
                       "account": badge["account"], "key": badge["key"],
                       "shortcut": badge.get("shortcut", "")}
            menu.connect("activate", lambda _, data: request(data), payload)
            items.append(menu)
        return items
