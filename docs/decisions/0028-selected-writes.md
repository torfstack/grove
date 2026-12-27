# Selected-folder deletion and re-selection

Accepted for [GROV-6](../spec/000027-selected-writes-design.md).

A missing local path can be a move into an excluded folder. In selected
mode, require explicit deletion review even under an automatic conflict
policy. Protect selected roots and structural ancestors. Reject ambiguous
tracked Drive moves.

Preserve excluded baselines. When expanding scope, run a download-only
attempt before resuming uploads. This can delay unrelated uploads until
the user reconciles retained edits. It prevents silent publication of
changes made while a folder was excluded.
