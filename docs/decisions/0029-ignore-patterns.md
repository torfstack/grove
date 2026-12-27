# Ignore rules share the folder selection revision

Accepted for [GROV-15](../spec/000028-ignore-patterns-design.md).

Store rules with the profile selection. A rule edit increments its revision
so the existing recovery journal and settings lease protect scope changes.
Keep excluded baselines. Removing a pattern triggers a download-only pass
even if another rule still covers the same paths. This can delay uploads.

Ignore rules hide descendants from the plan. A folder Trash operation could
still affect those descendants, so block folder deletion with active rules
and require explicit file deletion review. Reject rules that mask selected
roots to keep Drive folder identity checks meaningful.
