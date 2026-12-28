# Stage unsigned Linux release drafts

[GROV-23](../spec/000036-linux-release-design.md) uses the existing package
scripts in Docker. The test baseline is the same source with version 0.0.0,
so this checks packaging transactions independently of profile migration.
Only the draft job can write releases. A public release still needs the
licensing and signing decisions in [decision 32](0032-linux-install.md).
Dry runs need neither publisher credentials nor a Google client.
