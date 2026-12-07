# Ignoring

## Files

You can ignore files by adding to your config file. All ways of ignoring files below should follow the [gitignore](https://git-scm.com/docs/gitignore) convention.

```yaml
ignore_files:
  - other/files/in/repo
  - globs/too/*
```

!!! note "`.git`"
    woke-detector will always ignore the `.git` directory so there's no need to include it in any of the ignore configurations.

`woke-detector` will also automatically ignore anything listed in `.gitignore`, `.ignore`, and `.git/info/exclude`.

## `.woke-detectorignore`

You may also specify a `.woke-detectorignore` file to add additional ignore files.
This follows the [gitignore](https://git-scm.com/docs/gitignore) convention. Legacy `.wokeignore` files are also supported.

See [.woke-detectorignore.example]({{config.repo_url}}/blob/main/.woke-detectorignore.example) for examples of files and dependency directories to ignore.

## In-line and next-line ignoring

There may be times where you don't want to ignore an entire file.
You may ignore a specific line for one or more rules by creating an in-line or next-line comment.

This functionality is very rudimentary, it does a simple search for the phrase. Since
`woke-detector` is just a text file analyzer, it has no concept of the comment syntax for every file
type it might encounter.

For in-line ignoring, simply add the following to the line you wish to ignore, using comment syntax that is supported for your file type.

!!! danger
    Make sure the ignore directive is correctly commented for the source language.

Next-line ignoring works in a similar way. Instead of adding to the end of line you wish to ignore, you can create the ignore comment on its own line just before it. Any alphanumeric text to the left of the phrase will cause `woke-detector` to treat it as an in-line ignore, but any text to the right of the phrase will not be considered. Legacy `wokeignore:rule=` directives are also supported.

!!! note
    Next-line ignore comments takes precedence over in-line ignores, so try to only use one for any given line!

```bash
This line has RULE_NAME but will be ignored # woke-detectorignore:rule=RULE_NAME

# woke-detectorignore:rule=RULENAME
Here is another line with RULE_NAME that will be ignored

# a couple of examples ignoring the following line for the allowlist rule
allowlist # woke-detectorignore:rule=allowlist

# woke-detectorignore:rule=allowlist
allowlist

# a couple of examples doing the same for multiple rules
# rule names must be comma-separated with no spaces
allowlist and blocklist # woke-detectorignore:rule=allowlist,blocklist

# woke-detectorignore:rule=allowlist,blocklist
allowlist and blocklist

# woke-detectorignore:rule=allowlist text here won't be considered even if it contains allowlist
this line with allowlist will still be ignored
```

Here's an example in go:

```go
func main() {
  fmt.Println("here is the allowlist") // woke-detectorignore:rule=allowlist

  // woke-detectorignore:rule=blocklist
  fmt.Println("and here is the blocklist")
}
```

## Nested Ignore Files

`woke-detector` will apply ignore rules from nested ignore files to any child files/folders, similar to a nested `.gitignore` file. Nested ignore files work for any ignore file type listed above.

```txt
project
│   README.md
│   .woke-detectorignore (applies to whole project)
│
└───folder1
│   │   file011.txt
│   │   file012.txt
│   │   .woke-detectorignore (applies to file011.txt, file012.txt, and subfolder1)
│   │
│   └───subfolder1
│       │   file111.txt
│       │   file112.txt
│       │   ...
│
└───folder2
    │   file021.txt
    │   file022.txt
```
