---
title: "Clipboard Examples"
weight: 5
---

Copy the following tab-delimited text to the clipboard.

```text
Name	Species	Gender
Ariel	Mermaid	Female
Sebastian	Crab	Male
Chef Louis	Human	Male
Prince Eric	Human	Male
Ursula	Octopus	Female
```

### Print the table

Run `tabtomd` without flags to read the clipboard and print an aligned table.

```bash
tabtomd
```

```text
| Name        | Species | Gender |
| ----------- | ------- | ------ |
| Ariel       | Mermaid | Female |
| Sebastian   | Crab    | Male   |
| Chef Louis  | Human   | Male   |
| Prince Eric | Human   | Male   |
| Ursula      | Octopus | Female |
```

### Replace the clipboard contents

```bash
tabtomd --paste
```

You can now paste the Markdown into your document. Add `--no-pretty` for
compact Markdown.

### Save the table to a file

```bash
tabtomd --output characters.md
```

This leaves the clipboard unchanged and replaces the contents of `characters.md`.
