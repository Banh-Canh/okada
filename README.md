# Okada 🖋️

Okada is a powerful command-line tool for interacting with your self-hosted [Memos](https://github.com/usememos/memos) instance. Create, edit, and manage your notes without ever leaving the terminal.

It uses a fast, built-in fuzzy finder to help you navigate your memos and opens your default text editor for a seamless writing experience.

---

## Features

- **📝 Full Memo Management**: Create, edit, delete, and print memos.
- **✏️ Editor Integration**: Composes and edits memos in your default text editor (`$EDITOR`).
- **🔍 Interactive Fuzzy Finder**: Quickly find the exact memo you're looking for.
- **🚀 Self-Contained**: A single, fast binary with no external dependencies required for the finder.
- **🔐 Secure**: Your API token is stored locally and never exposed.

---

## Prerequisites

Before you begin, ensure you have the following:

1. A running instance of **Memos**.
2. Your **`$EDITOR`** environment variable must be set to your preferred terminal editor.

   ```sh
   # Example for vim
   export EDITOR=vim

   # Example for nano
   export EDITOR=nano

   # Example for VS Code (if you want to use it from the terminal)
   export EDITOR="code -w"
   ```

---

## Installation

### From Source

If you have Go installed, you can build and install `okada` with a single command:

```sh
go install [github.com/Banh-Canh/okada@latest](https://github.com/Banh-Canh/okada@latest)
```

### From Releases

Alternatively, you can download a pre-compiled binary for your operating system from the project's Releases page.

## Configuration

Once installed, run:

```bash
okada login -t <accesstoken> -h https://<your-memos-instance>
```

## Usage

You can now run any command:

```bash
okada memos --help
A command to manage your memos. Use one of the available subcommands (create, edit, delete, print).

Usage:
  okada memos [command]

Available Commands:
  create      Create a new memo
  delete      Select and delete a memo
  edit        Select and edit an existing memo
  print       Select and print a memo's content

Flags:
  -h, --help   help for memos

Use "okada memos [command] --help" for more information about a command.
```

## Arguments and Flags

See [Documentations](docs/okada.md).
