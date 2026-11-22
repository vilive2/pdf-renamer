# PDF Renamer

A command-line tool written in Go that automatically renames PDF books and research papers using information extracted from their contents.

The application scans a directory for PDF files, extracts selectable text, identifies document metadata, generates a consistent filename, and safely renames the file without overwriting an existing file.

## Features

- Scans a directory for PDF files (case-insensitive `.pdf` extension).
- Extracts selectable PDF text using Poppler's `pdftotext` command.
- Attempts to identify:
  - Document title
  - Author(s)
  - Publication year
  - Document type (book, research paper, or unknown)
- Generates filenames in the following format:

  ```text
  <Year> - <Title> - <Authors>.pdf
  ```

- Sanitizes filenames by removing characters that are invalid on common filesystems.
- Handles filename collisions by adding a numeric suffix, for example:
  `2024 - Example Title - Author (1).pdf`.
- Avoids overwriting existing files.
- Uses Go's standard library for application code; no third-party Go modules are required.

## Requirements

- Go (1.XX or later)
- Poppler utilities (`pdftotext`)

### Install Poppler on Ubuntu

```bash
sudo apt update
sudo apt install poppler-utils
```

Check that `pdftotext` is available:

```bash
pdftotext -v
```

## Build

Clone the repository and move into the project directory:

```bash
git clone <repository-url>
cd pdf-renamer
```

Build the CLI:

```bash
go build -o pdfrenamer ./cmd/pdfrenamer
```

## Usage

Run the application by passing the directory containing your PDF files:

```bash
./pdfrenamer /path/to/pdf-directory
```

The current scanner processes PDF files directly inside the specified directory. It does not scan subdirectories.

**Important:** The current version renames files in place. Test it on a copy of your PDFs before using it on your original collection.

## Project Structure

```text
pdf-renamer/
├── cmd/
│   └── pdfrenamer/
│       └── main.go
├── internal/
│   ├── scanner/
│   │   └── scanner.go
│   ├── extractor/
│   │   └── pdf.go
│   ├── metadata/
│   │   ├── metadata.go
│   │   ├── title.go
│   │   ├── author.go
│   │   ├── year.go
│   │   ├── classify.go
│   │   └── extract.go
│   ├── naming/
│   │   ├── naming.go
│   │   └── naming_test.go
│   └── renamer/
│       ├── renamer.go
│       └── renamer_test.go
└── go.mod
```

## How It Works

1. **Scan:** Read the target directory and collect PDF files.
2. **Extract:** Run `pdftotext` to obtain the document's selectable text. Each extraction has a timeout.
3. **Analyze:** Apply heuristic rules to estimate the title, authors, year, and document type.
4. **Generate:** Build and sanitize a filename from the extracted metadata.
5. **Rename:** Create the destination without replacing an existing file. If the name is already taken, try a numbered suffix.

## Limitations

- **No OCR:** Scanned/image-only PDFs without a selectable text layer are not supported.
- **Heuristic metadata extraction:** PDF layouts vary widely. The detected title, authors, year, and document type may be incomplete or incorrect.
- **Non-recursive scan:** Only PDFs directly inside the supplied directory are processed.
- **External executable:** `pdftotext` must be installed and available in `PATH`.
- **Platform considerations:** The current safe-renaming implementation uses filesystem hard links. It is intended for filesystems that support hard links; it does not silently fall back to an overwrite-prone rename operation.

## Development

Format the Go source:

```bash
gofmt -w .
```

Run tests:

```bash
go test -v ./...
```

Run static analysis:

```bash
go vet ./...
```

Build:

```bash
go build -o pdfrenamer ./cmd/pdfrenamer
```

## License

No license has been specified yet. Add a `LICENSE` file before distributing or accepting contributions.
