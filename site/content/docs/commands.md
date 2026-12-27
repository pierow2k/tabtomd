---
title: "Usage and Flags"
weight: 3
---

```text
tabtomd [flags]
```

Run `tabtomd` to read tab-delimited text from the clipboard and print
Markdown to standard output. For file input, always put `--input` or `-i`
before the filename. The first row becomes the header.

### Flags

| Short | Long | Effect |
| --- | --- | --- |
| `-h` | `--help` | Show usage and examples. |
| `-i` | `--input FILE` | Read tab-delimited text from a file. |
| `-n` | `--no-pretty` | Produce compact Markdown without column alignment. |
| `-o` | `--output FILE` | Write Markdown to a file, replacing its contents. |
| `-p` | `--paste` | Replace the clipboard contents with Markdown. |
| `-q` | `--quiet` | Suppress status messages while keeping errors visible. |
| `-v` | `--version` | Show the version, build details, and license. |

Choose one output destination. Combining `--output` and `--paste` is an error.

Alignment pads columns to at least three and at most 50 display columns.
Longer values stay intact and can extend past the aligned column boundary.

See the [file examples](/docs/file_examples/), [clipboard examples](/docs/paste_examples/),
or [built-in help](/docs/help_examples/).
