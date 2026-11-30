# Dependency upkeep

- decision: Resume the retained 3.4.1 candidate rather than fork a duplicate. Frontend registry versions remain current on 2026-11-30; the release-facing guide correction remains blocked on explicit documentation-edit permission.
- finding: A fresh read-only Go module check identifies 13 available upstream updates, including goja. Advance and validate those routine dependencies within the retained candidate while preserving the documentation boundary.
