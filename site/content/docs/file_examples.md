---
title: "File Examples"
weight: 4
---

Save the following tab-delimited text as `characters.tsv`.

```text
Name	Species	Gender
Ariel	Mermaid	Female
Sebastian	Crab	Male
Chef Louis	Human	Male
Prince Eric	Human	Male
Ursula	Octopus	Female
```

### Print an aligned table

```bash
tabtomd --input characters.tsv
```

The first row supplies the column names.

```text
| Name        | Species | Gender |
| ----------- | ------- | ------ |
| Ariel       | Mermaid | Female |
| Sebastian   | Crab    | Male   |
| Chef Louis  | Human   | Male   |
| Prince Eric | Human   | Male   |
| Ursula      | Octopus | Female |
```

### Save the table to a file

```bash
tabtomd -i characters.tsv -o characters.md
```

This replaces any existing contents of `characters.md`. Add `--quiet` to
suppress the success message.

### Print compact Markdown

```bash
tabtomd -i characters.tsv --no-pretty
```

### Copy the result to the clipboard

```bash
tabtomd -i characters.tsv --paste
```
