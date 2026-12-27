% tabtomd(1) Version {{version}}| General Commands Manual
%
% {{date}}

# NAME

**tabtomd** - Convert tab-delimited data into a Markdown table

# SYNOPSIS

**tabtomd** [**-i** *file*] [**-n**] [**-o** *file* | **-p**] [**-q**]

# DESCRIPTION

By default, **tabtomd** reads the clipboard and writes Markdown to standard
output. Use **-i** to read a file. The first row supplies the column names.
Each subsequent nonblank row must have the same number of fields.

Columns align by default. Padding stops at 50 display columns. Longer
values are preserved in full. Use **-n** for compact output.

# OPTIONS

**-h**, `--help`
:   Show usage and examples.

**-i**, `--input` *file*
:   Read tab-delimited text from *file*.

**-n**, `--no-pretty`
:   Omit column alignment.

**-o**, `--output` *file*
:   Write Markdown to *file*, replacing its contents. Cannot be used with **-p**.

**-p**, `--paste`
:   Replace the clipboard contents with the Markdown table.

**-q**, `--quiet`
:   Suppress status messages. Errors still appear on standard error.

**-v**, `--version`
:   Show the version, build details, and license.

# EXAMPLES

Print a table from the clipboard.

    tabtomd

Convert a file to compact Markdown.

    tabtomd --input characters.tsv --no-pretty

Save an aligned table to a file.

    tabtomd -i characters.tsv -o characters.md

Copy the converted table to the clipboard without printing a status message.

    tabtomd -i characters.tsv --paste --quiet

# COPYRIGHT

Copyright (C) {{copyright_date}} Pierow2K. Released under the MIT License.
