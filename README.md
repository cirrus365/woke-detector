# woke-detector

`woke-detector` is a text-file linter that flags selected terms associated with woke
language for review. The default rules include phrases such as “diversity,
equity, and inclusion”, “systemic racism”, and “unconscious bias”, as well as
terms such as `allowlist` and `blocklist`.

Matching is case-insensitive and literal, including the listed space, hyphen,
underscore and concatenated variants. It searches text and file paths rather
than understanding context, so a finding is a prompt to review the usage, not
a determination of intent. The short acronym `DEI` is matched only as a whole
ASCII word. See [the default rules](pkg/rule/default.yaml) for the complete list.
Rules can be overridden, disabled, or supplemented in `.woke-detector.yaml`.
Existing `.woke.yaml` configurations and `wokeignore` directives are also supported.

## Install `woke-detector`

Build this version locally with Go 1.18 or later:

```sh
go build -o woke-detector ./cmd/woke-detector
./woke-detector path/to/source
```

## Documentation

See [usage](docs/usage.md), [rules](docs/rules.md), and [ignoring findings](docs/ignore.md).

## Contributing

Please read [CONTRIBUTING.md](CONTRIBUTING.md) for details on contributing.

## Authors

- **Caitlin Elfring** - [caitlinelfring](https://github.com/caitlinelfring)

Based on [woke](https://github.com/get-woke/woke) and its contributors.

## License

This application is licensed under the [MIT License](LICENSE).
