#

<p align="center">
<img alt="woke logo" src="https://raw.githubusercontent.com/get-woke/woke/main/assets/default-monochrome.svg" width="200" />
<p align="center">{{ config.site_description }}</p>
</p>

<div align="center">
  <a href="{{config.repo_url}}/releases">
    <img alt="GitHub latest release" src="https://img.shields.io/github/v/release/get-woke/woke?logo=github&sort=semver">
  </a>
  <a href="{{config.repo_url}}/releases">
    <img alt="GitHub Downloads" src="https://img.shields.io/github/downloads/get-woke/woke/total">
  </a>
  <a href="{{config.repo_url}}/blob/main/LICENSE">
    <img alt="License" src="https://img.shields.io/badge/license-MIT-blue.svg">
  </a>
  <a href="https://codecov.io/gh/get-woke/woke/branch/main">
    <img alt="Code Coverage" src="https://codecov.io/gh/get-woke/woke/branch/main/graph/badge.svg?token=BP133BM3HP">
  </a>
  <a href="https://github.com/avelino/awesome-go#other-software">
    <img alt="Mentioned in Awesome Go" src="https://awesome.re/mentioned-badge.svg">
  </a>
</div>

---

## About

`woke` is a text-file linter that flags configured terms associated with woke
language for review. It matches text literally and case-insensitively, without
interpreting context or intent. The [default rules](rules.md) can be customized.

{% include "about.md" %}
