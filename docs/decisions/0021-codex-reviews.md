# Codex GitHub reviews

Supersedes decision 0009 on adoption. Use a single completed Codex review
for each ready PR targeting main. Keep the existing CI and merge requirements.

Connect torfstack/grove in [Codex settings](https://chatgpt.com/settings/code-review)
using an account with review access. Prefer manual review to avoid repeat reviews
on fix pushes. If automatic review has already started, use that review.
Otherwise post `@codex review` on the PR. No API key or ChatGPT credential is
stored in Actions. Subscription usage limits apply.

Check the integration response against the reviewed commit. Read findings
and threads, fix valid issues and verify fresh CI. If the integration is
unavailable, record the blocker and keep the PR open. Follow AGENTS.md.
Disabling the old GitHub App for Grove is a separate account setting.
