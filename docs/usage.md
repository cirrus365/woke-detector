# Usage

{% include "woke-detector.md" %}

## Config file

Configure custom rules in `.woke-detector.yaml` or `.woke-detector.yml`. The current directory takes precedence over `$HOME`. Within each directory, `.woke-detector.yaml` takes precedence over `.woke-detector.yml`, then the legacy `.woke.yaml` and `.woke.yml` names:

- `current working directory`
- `$HOME`

The file is picked up automatically without needing to supply it with the `-c` flag.

See [example.yaml]({{config.repo_url}}/blob/main/example.yaml) for an example of adding custom rules.
You can also supply your own rules with `-c path/to/rules.yaml` if you want to handle different rulesets.

### Remote config file

You can also use a remote config file by providing a publicly-accessible URL.

```bash
$ woke-detector -c https://example.com/rules.yaml
No findings found.
```

## Inputs

### File globs

By default, `woke-detector` will run against all text files in your current directory.
To change this, supply a space-separated list of globs as the first argument.

This can be something like `**/*.go`, or a space-separated list of filenames.

```bash
$ woke-detector -o simple test.txt
test.txt:1:0: [warning] `unconscious bias` matches a configured term, review its use
```

### STDIN

You can also provide text to `woke-detector` via STDIN (Standard Input)

```bash
$ echo "unconscious bias" | woke-detector --stdin -o simple
/dev/stdin:1:0: [warning] `unconscious bias` matches a configured term, review its use
```

This option may not be used at the same time as [File Globs](#file-globs)

## Outputs

Options for output include text (default), simple, json, github-actions, sonarqube, or checkstyle format.
The following fields are supported, depending on format:

| Field        | Description                                       |
| ------------ | ------------                                      |
| filepath     | Relative path to file including filename          |
| rulename     | Name of the rule from the config file             |
| termname     | Specific term that was found in the text          |
| alternative  | List of alternative terms to use instead          |
| note         | Note about reasoning for inclusion                |
| severity     | From config, one of "error", "warning", or "info" |
| optionbool   | Option value, true or false                       |
| linecontents | Contents of the line with finding                 |
| lineno       | Line number, 1 based                              |
| startcol     | Starting column number, 0 based                   |
| endcol       | Ending column number, 0 based                     |
| description  | Description of finding                            |

Output is sent to STDOUT (Standard Output), which may be redirected to a file to save the results of a scan.

### Text

!!! example ""
    `woke-detector -o text`

`text` is the default output format for woke-detector. Displays each result on two lines. Includes color formatting if the terminal supports it.

#### Structure

```text
<filepath>:<lineno>:<startcol>-<endcol>: <description> (<severity>)
<linecontents>
```

### Simple

!!! example ""
    `woke-detector -o simple`

`simple` is a format similar to text, but without color support and with each result on a single line.

#### Structure

```text
<filepath>:<lineno>:<startcol>: <description>
```

### GitHub Actions

!!! example ""
    `woke-detector -o github-actions`

The `github-actions` output type is intended for integration with [GitHub Actions](https://github.com/features/actions).

#### Structure

```text
::<severity> file=<filepath>,line=<lineno>,col=<startcol>::<description>
```

### JSON

!!! example ""
    `woke-detector -o json`

Outputs the results as a series of [`json`](https://www.json.org/json-en.html) formatted structures, one per line. In order to parse as a JSON document, each line must be processed separately. This output type includes every field available in woke-detector.

#### Structure

!!! info inline end
    Actual output from woke-detector will be consolidated JSON. Pretty-JSON here is just for readability.

```json
{
  "Filename": "<filepath>",
  "Results": [
    {
      "Rule": {
        "Name": "<rulename>",
        "Terms": [
          "<termname>",
          ...
        ],
        "Alternatives": [
          "<alternative>",
          ...
        ],
        "Note": "<note>",
        "Severity": "<severity>",
        "Options": {
          "WordBoundary": <optionbool>,
          "WordBoundaryStart": <optionbool>,
          "WordBoundaryEnd": <optionbool>,
          "IncludeNote": <optionbool>
        }
      },
      "Finding": "<termname>",
      "Line": "<linecontents>",
      "StartPosition": {
        "Filename": "<filepath>",
        "Offset": 0,
        "Line": <lineno>,
        "Column": <startcol>
      },
      "EndPosition": {
        "Filename": "<filepath>",
        "Offset": 0,
        "Line": <lineno>,
        "Column": <endcol>
      },
      "Reason": "<description>"
    }
  ]
}
```

### SonarQube

!!! example ""
    `woke-detector -o sonarqube`

Format used to populate results into [SonarQube](https://www.sonarqube.org/). Run `woke-detector` and save its output before executing SonarQube analysis. For details, see [Generic Issue Input Format](https://docs.sonarqube.org/latest/analysis/generic-issue/) and the `sonar.externalIssuesReportPaths` analysis parameter.

#### Structure

!!! info inline end
    Actual output from woke-detector will be consolidated JSON. Pretty-JSON here is just for readability.

```json
{
  "issues": [
    {
      "engineId": "woke-detector",
      "ruleId": "<rulename>",
      "primaryLocation": {
        "message": "<description>",
        "filePath": "<filepath>",
        "textRange": {
          "startLine": <lineno>,
          "startColumn": <startcol>,
          "endColumn": <endcol>
        }
      },
      "type": "CODE_SMELL",
      "severity": "<sonarqubeseverity>"
    }
  ]
}
```

!!! note
    `<sonarqubeseverity>` is mapped from severity, such that an error in `woke-detector` is translated to a `MAJOR`, warning to a `MINOR`, and info to `INFO`

### Checkstyle

!!! example ""
    `woke-detector -o checkstyle`

Format used to populate results into the [Checkstyle](https://checkstyle.org/) XML format.

#### Structure

```xml
<?xml version="1.0" encoding="UTF-8"?>
<checkstyle version="5.0">
  <file name="filepath">
    <error column="startcol" line="lineno" message="description" severity="severity" source="woke-detector"></error>
  </file>
</checkstyle>
```

## Exit Code

By default, `woke-detector` will exit with a successful exit code when there are any rule failures.
The idea is, if you run `woke-detector` on PRs, you may not want to block a merge, but you do
want to inform the author that they can make better word choices.

If you're using `woke-detector` on PRs, you can choose to enforce these rules with a non-zero
exit code by running `woke-detector --exit-1-on-failure`.

## Parallelism

!!! error "Advanced Configuration"
    It's unlikely that you will need to adjust parallelism. But in case you do, if you are running `woke-detector`
    with limited resources, and/or against a very large directory, you may want to restrict the number of
    threads that `woke-detector` uses.

By default, `woke-detector` will parse files in parallel and will consume as many resources as it can, unbounded.
This means `woke-detector` will be fast, but might run out of memory, depending on how large the files/lines are.

We can limit these allocations by bounding the number of files read in parallel. To accomplish this,
set the environment variable `WORKER_POOL_COUNT` to an integer value of the fixed number of goroutines
you would like to spawn for reading files.

Read more about go's concurrency patterns [here](https://blog.golang.org/pipelines).
