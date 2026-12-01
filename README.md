# PDF Renamer

A concurrent command-line application written in Go that automatically renames PDF files using metadata extracted from their contents.

PDF Renamer scans a directory for PDF files, extracts selectable text using Poppler's `pdftotext`, identifies document metadata, generates a consistent filename, and safely renames the file.

## Features

- Scans a directory for PDF files (non-recursive).
- Extracts selectable PDF text using Poppler's `pdftotext`.
- Uses heuristic-based extraction to identify:
  - Document title
  - Authors
  - Publication year
  - Document type (Book, Research Paper, or Unknown)
- Generates sanitized filenames from the extracted metadata.
- Handles filename collisions without overwriting existing files.
- Processes PDFs concurrently using configurable worker pools and Go channels.
- Continues processing other files when an individual PDF fails.
- Uses bounded channels to apply backpressure between pipeline stages.

## How it works

The application uses a concurrent producer-consumer pipeline:

```text
                 Scanner
                    |
                pathBuffer
                    |
          +---------+---------+
          |         |         |
       Extractor Extractor Extractor ... (N workers)
          |         |         |
          +---------+---------+
                    |
               contentBuffer
                    |
          +---------+---------+
          |         |         |
        Processor Processor Processor ... (N workers)
          |         |         |
          +---------+---------+
                    |
               renameBuffer
                    |
                 Renamer
                    |
               resultBuffer
                    |
              Result collector
```

### Pipeline stages

1. **Scanner:** Streams PDF paths from the target directory.
2. **Extractor workers:** Run `pdftotext` to extract text from each PDF.
3. **Processing workers:** Extract metadata and generate the destination filename.
4. **Renamer workers:** Rename files using collision-safe filesystem operations.
5. **Result collector:** Collects successful operations and per-file errors.

The stages communicate through buffered Go channels. Worker pools are coordinated with `sync.WaitGroup`, and channels are closed after their producers have completed.

## Requirements

- Go
- Poppler utilities (`pdftotext`)

### Install Poppler on Ubuntu/Debian

```bash
sudo apt update
sudo apt install poppler-utils
```

Verify the installation:

```bash
pdftotext -v
```

## Build

Clone the repository:

```bash
git clone https://github.com/vilive2/pdf-renamer.git
cd pdf-renamer
```

Build the application:

```bash
go build -o pdfrenamer ./cmd/pdfrenamer
```

## Usage

Pass the directory containing PDFs as the command-line argument:

```bash
./pdfrenamer /path/to/pdf-directory
```

The application prints each successful rename, skipped file, or processing error, followed by a summary.

**Note:** The application renames files in place. Test it on a copy of your PDF directory before using it on your original files.

## Worker configuration

Worker counts and channel capacities are configured in `cmd/pdfrenamer/main.go`.

Example configuration:

```go
config := pipeline.Config{
    ExtractWorkers: 8,
    ProcessWorkers: 2,
    RenameWorkers:  1,

    PathBufferSize:    100,
    ContentBufferSize: 10,
    RenameBufferSize:  100,
}
```

The worker counts can be adjusted according to the machine, PDF sizes, storage performance, and workload. The configuration above is the fastest of the configurations tested so far in the benchmark below; it is not guaranteed to be optimal on every system.

## Performance benchmark

The following configurations were tested:

| Configuration | Extract workers | Process workers | Rename workers | Time | Speedup | Time reduction |
|---|---:|---:|---:|---:|---:|---:|
| A | 1 | 1 | 1 | 135.28 s | 1.00x | — |
| B | 2 | 2 | 1 | 68.14 s | 1.99x | 49.6% |
| C | 4 | 2 | 1 | 41.18 s | 3.29x | 69.6% |
| D | 8 | 2 | 1 | 37.01 s | 3.65x | 72.7% |

The fastest tested configuration (8 extraction, 2 processing, and 1 renaming worker) completed in **37.01 seconds**, compared with **135.28 seconds** for the 1/1/1 baseline. This is approximately **3.65x speedup** and **72.7% lower elapsed time**.

Measured maximum resident memory was similar across these runs:

| Configuration | Maximum RAM |
|---|---:|
| A | 39,072 KB |
| B | 39,284 KB |
| C | 39,148 KB |
| D | 38,600 KB |

These are measurements from one test workload and machine. Results will vary with PDF sizes, storage, CPU, available memory, and system load. The 8-worker configuration was the fastest among the configurations tested, but further testing is needed to determine the best setting for other workloads.

### Benchmark methodology

Each configuration should be run against a fresh copy of the same original PDF dataset. Example:

```bash
/usr/bin/time -f "Elapsed: %e seconds | Max RAM: %M KB" \
    ./pdfrenamer /path/to/fresh-pdf-copy
```

Repeat each configuration multiple times and compare median elapsed time for more reliable results.

## Project structure

```text
pdf-renamer/
├── cmd/
│   └── pdfrenamer/
│       └── main.go
├── internal/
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
│   │   └── naming.go
│   ├── pipeline/
│   │   └── pipeline.go
│   ├── renamer/
│   │   └── renamer.go
│   └── scanner/
│       └── scanner.go
└── go.mod
```

## Development and testing

Format the code:

```bash
gofmt -w .
```

Run tests:

```bash
go test ./...
```

Run the race detector:

```bash
go test -race ./...
```

Run static analysis:

```bash
go vet ./...
```

Build:

```bash
go build ./...
```

## Limitations

- Scans only the specified directory; it does not recursively scan subdirectories.
- Extracts selectable text only. Scanned/image-only PDFs require OCR and are not supported.
- Metadata extraction is heuristic-based, so titles, authors, years, and document types may not always be identified correctly.
- Requires Poppler's `pdftotext` executable.
- Safe renaming uses filesystem hard links and therefore requires hard-link support on the filesystem.
- Benchmark results depend on the test dataset and machine.

## License

No license has been specified yet.
