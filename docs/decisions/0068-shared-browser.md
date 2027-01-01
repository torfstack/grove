# Browse Shared with me and reserve direct downloads

[GROV-151](https://torfstack.atlassian.net/browse/GROV-151) and
[issue #203](https://github.com/torfstack/grove/issues/203) extend
[shared shortcuts](0067-shared-access.md) to files and folders selected
directly from the desktop browser.

## Discovery

Use Drive's [sharedWithMe collection and child queries](https://developers.google.com/workspace/drive/api/guides/search-files).
Read every page for the current directory and reject incomplete results.
Search the current listing by owner or name. Exclude organization Shared
drives. A browser request carries the connection and opaque item keys.
Resolve the trail from Drive again on navigation, opening a web item and
confirming a download. Keep resource keys and owner metadata out of the
profile. Build Drive links from verified identifiers.

## Storage

Preserve the existing My Drive destination. Keep direct downloads in a
registered sibling called `Shared with me` under the same profile lock.
The first reservation requires an empty or absent directory. Pin its
identity and marker. Refuse overlapping destinations and ambiguous names.
Two accounts using the same parent cannot both reserve that sibling.
Reset retires the profile before releasing both registrations and keeps
files on disk.

Use the original shortcut when the target already has one. A new shortcut
to a directly selected folder links to the verified offline directory.
Check overlapping descendants and preserve retained copies. A direct
file selection covers one filename. Never treat its containing directory
as approved for uploads.

## Transfer boundary

Preview the destination, file count, eligible bytes and skips, then check
again before saving. For each sync require the original share in a complete
listing and check the identity chain, target name and type. Losing access
or moving an item cannot authorize deletion. Reuse the shared journal,
limits and explicit upload approval from decision 67. Shared files can
receive content edits. Shared folders can also receive additions. Keep
Google-native documents and restricted downloads online.
