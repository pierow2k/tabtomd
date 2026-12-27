# tabtomd
<!-- markdownlint-disable no-inline-html no-emphasis-as-heading -->
![tabtomd Banner](./doc/tabtomd_banner-1200x400.png)

![Website](https://img.shields.io/website?url=https%3A%2F%2Ftabtomd.daspyro.de)
 ![GitHub go.mod Go version](https://img.shields.io/github/go-mod/go-version/pierow2k/tabtomd) ![License](https://img.shields.io/github/license/pierow2k/tabtomd) ![Libraries.io dependency status for GitHub repo](https://img.shields.io/librariesio/github/pierow2k/tabtomd) [![Codacy Badge](https://app.codacy.com/project/badge/Grade/086e9addfdba490aa0669cc094b8fe0e)](https://app.codacy.com/gh/pierow2k/tabtomd/dashboard?utm_source=gh&utm_medium=referral&utm_content=&utm_campaign=Badge_grade)

**Transform Tab-Delimited Data into Polished Markdown Tables in Seconds**

Run `tabtomd` to convert tab-delimited text from the clipboard into a Markdown
table on standard output. Use `--input` to read a file, `--output` to save the
table, or `--paste` to replace the clipboard contents with Markdown.

Columns align by default. Padding stops at 50 display columns, and longer
values stay intact. Use `--no-pretty` for compact output.

**You can find more detailed information on the tabtomd website at
[https://tabtomd.daspyro.de](https://tabtomd.daspyro.de)**

<!-- TABLE OF CONTENTS -->
<details closed="closed">
  <summary><h2 style="display: inline-block">Table of Contents</h2></summary>

- [Usage](#usage)
  - [Flags](#flags)
- [Examples](#examples)
  - [Convert Clipboard Data to Markdown Table](#convert-clipboard-data-to-markdown-table)
  - [Convert Tab-Delimited File to Markdown Table](#convert-tab-delimited-file-to-markdown-table)
  - [Save Markdown Table to a File](#save-markdown-table-to-a-file)
  - [Paste Markdown Table to the Clipboard](#paste-markdown-table-to-the-clipboard)
  - [Suppressing Status Messages](#suppressing-status-messages)
  - [Avoid alignment with the `--no-pretty` flag](#avoid-alignment-with-the---no-pretty-flag)
- [Installation](#installation)
- [License](#license)

</details>

## Usage

```text
tabtomd [flags]
```

### Flags

File names require the corresponding flag. Choose either `--output` or
`--paste` to redirect the result.

| Short | Long              | Description                                     |
| ----- | ----------------- | ----------------------------------------------- |
| `-h`  | `--help`          | Show help and usage information                 |
| `-i`  | `--input` string  | Read input from file                            |
| `-n`  | `--no-pretty`     | Disable column alignment (output compact table) |
| `-o`  | `--output` string | Write output to file                            |
| `-p`  | `--paste`         | Paste results to the clipboard                  |
| `-q`  | `--quiet`         | Suppress status messages                        |
| `-v`  | `--version`       | Show version, build details, and license        |

## Examples

### Convert Clipboard Data to Markdown Table

If the clipboard contains tab-delimited data such as this:

```text
Name	Species	Gender
Ariel	Mermaid	Female
Sebastian	Crab	Male
Chef Louis	Human	Male
Prince Eric	Human	Male
Ursula	Octopus	Female
```

Running `tabtomd` without any options produces output like this:

```bash
$ tabtomd
| Name        | Species | Gender |
| ----------- | ------- | ------ |
| Ariel       | Mermaid | Female |
| Sebastian   | Crab    | Male   |
| Chef Louis  | Human   | Male   |
| Prince Eric | Human   | Male   |
| Ursula      | Octopus | Female |
$
```

Which will in turn render Markdown like this:

| Name        | Species | Gender |
| ----------- | ------- | ------ |
| Ariel       | Mermaid | Female |
| Sebastian   | Crab    | Male   |
| Chef Louis  | Human   | Male   |
| Prince Eric | Human   | Male   |
| Ursula      | Octopus | Female |

### Convert Tab-Delimited File to Markdown Table

You can read input from a tab-delimited file using the `--input` flag:

```bash
$ tabtomd --input tsv_file.txt
| Name        | Species | Gender |
| ----------- | ------- | ------ |
| Ariel       | Mermaid | Female |
| Sebastian   | Crab    | Male   |
| Chef Louis  | Human   | Male   |
| Prince Eric | Human   | Male   |
| Ursula      | Octopus | Female |
$
```

### Save Markdown Table to a File

You can specify a file name using the `--output` flag to save the
generated Markdown table to a file:

```bash
$ tabtomd --output markdown_table.md
level=info msg="Markdown table successfully written to markdown_table.md"
$
```

### Paste Markdown Table to the Clipboard

You can paste the output of `tabtomd` to the clipboard using the `--paste` flag.

```bash
$ tabtomd --paste
level=info msg="Markdown table copied to clipboard."
$
```

### Suppressing Status Messages

When pasting the output of `tabtomd` to the clipboard or writing output
to a file, log messages are sent to stderr. You can suppress these log
messages using the `--quiet` flag.

```bash
$ tabtomd --quiet --output markdown_table.md
$
```

### Avoid alignment with the `--no-pretty` flag

By default, the columns in the Markdown table are aligned. If you want to
avoid the column alignment, use the `--no-pretty` flag:

```bash
$ tabtomd --no-pretty
| Name | Species | Gender |
| --- | --- | --- |
| Ariel | Mermaid | Female |
| Sebastian | Crab | Male |
| Chef Louis | Human | Male |
| Prince Eric | Human | Male |
| Ursula | Octopus | Female |
$
```

## Installation

Precompiled binaries are available for most popular platforms. Visit the
[Releases](https://github.com/pierow2k/tabtomd/releases) page to download
the appropriate binary for your operating system and architecture.

## License

`tabtomd` is distributed under the MIT License. See the [LICENSE](LICENSE)
file for more details.
