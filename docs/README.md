# woke-detector documentation site

woke-detector uses the [material](https://squidfunk.github.io/mkdocs-material/) MkDocs theme.

The GitHub Pages site is at <https://cirrus365.github.io/woke-detector/>.

See [mkdocs.yml](../mkdocs.yml) for details.

## Running locally

```bash
docker build -t woke-detector-mkdocs -f docs/Dockerfile .
docker run --rm -v `pwd`:/workdir -w /workdir -p 8000:8000 woke-detector-mkdocs
```

You can now access the site locally via `http://localhost:8000`. Auto-reload is enabled

## Deploying

In repository Settings → Pages, set **Build and deployment → Source** to
**GitHub Actions**. The documentation workflow builds pull requests and
deploys the generated site on pushes to `main`.
