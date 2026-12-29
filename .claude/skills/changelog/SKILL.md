---
name: changelog
description: Write a CHANGELOG.md entry for this repo. Use after landing a feature, refactor, or fix that warrants a version bump — it holds the exact entry format and version-numbering rule.
---

# CHANGELOG entry

Append a new entry at the **top** of `CHANGELOG.md`, autoincrementing the version.

Include the `### Breaking changes` block **only** when such changes are present; omit the
whole block otherwise. Drop any of `Added`/`Changed`/`Fixed` that has no items.

```
## [*.*.*] YYYY-MM-DD hh:mm, [Feature name]

### Added
-
### Changed
-
### Fixed
-
### Breaking changes [show this block if such changes present]
-
---
```
