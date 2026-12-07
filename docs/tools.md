# Tools

## Pre-commit hook

`woke-detector` can run as a [pre-commit](https://pre-commit.com/) hook. After
installing it on your `PATH`, add this local hook to `.pre-commit-config.yaml`:

```yaml
repos:
  - repo: local
    hooks:
      - id: woke-detector
        name: woke-detector
        entry: woke-detector --exit-1-on-failure
        language: system
```
