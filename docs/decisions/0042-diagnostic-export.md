# Save a minimal local JSON report

[Spec 48](../spec/000048-diagnostic-export-design.md) stores a new report
under the account configuration directory, separate from the sync tree.
Never serialize the full status object. Omit unavailable observations and
replace unrecognized labels with unknown. Show the output path only to
the desktop user. The user controls review, sharing and removal.
