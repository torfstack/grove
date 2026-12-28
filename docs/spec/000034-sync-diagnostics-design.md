# Desktop sync diagnostics

[GROV-21](https://torfstack.atlassian.net/browse/GROV-21) helps users identify the latest failed attempt and recover safely.

Show the attempt time, a short cause and the next step. Distinguish rejected authorization, connectivity, timeouts, local and Drive access, interruption and unknown failures. An unrecognized 403 can have several causes. Never guess from raw text. Route users to Account or Activity to check their connection or affected items.

Current recovery, incomplete population and conflicts take priority over historical results. Present validated profile paths when available. Queuing a sync always uses the existing scheduler and recovery checks. Keep incomplete listings fail-closed and require confirmation for conflict choices and disconnection. Never expose response bodies, credentials, Drive IDs or file contents in diagnostics.
