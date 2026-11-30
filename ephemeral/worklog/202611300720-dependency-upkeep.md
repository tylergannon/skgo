# Dependency upkeep

- decision: Resume the retained 3.4.1 candidate rather than fork a duplicate. Frontend registry versions remain current on 2026-11-30; the release-facing guide correction remains blocked on explicit documentation-edit permission.
- finding: A fresh read-only Go module check identifies 13 available upstream updates, including goja. Advance and validate those routine dependencies within the retained candidate while preserving the documentation boundary.
- blocker: Independent review cannot start: the configured Claude runner reports that its login reached its time limit and requires `claude auth login` or an unattended OAuth token. No review result exists, so this dependency update cannot enter PR/release/adoption flow yet.
