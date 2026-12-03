# PDF Renamer

A concurrent command-line application written in Go that automatically renames PDF files using document metadata. It extracts text from PDFs, identifies bibliographic information, generates consistent filenames, and safely renames files without overwriting existing files.

Metadata extraction can use either local heuristics or an external AI provider (Google Gemini or OpenAI). The application communicates with these providers directly over HTTP using Go's standard library; it does not require provider SDKs or third-party Go modules.

## Features

- **Concurrent processing:** A bounded, multi-stage worker pipeline processes PDFs using goroutines and buffered channels.
- **PDF text extraction:** Uses Poppler's `pdftotext` utility to extract selectable text.
- **Configurable page limit:** Extracts text from only the first `max_pages` pages of each PDF.
- **Multiple metadata providers:**
  - `heuristic` — local rule-based extraction.
  - `gemini` — metadata extraction through the Google Gemini REST API.
  - `openai` — metadata extraction through the OpenAI Responses API.
- **Heuristic fallback:** When an AI provider request fails or returns unusable metadata, the application falls back to local heuristic extraction.
- **Structured metadata:** Extracts title, authors, publication year, and document type (`Book`, `Research Paper`, or `Unknown`).
- **Safe renaming:** Avoids overwriting existing files and handles filename collisions with numbered suffixes.
- **Configurable concurrency:** Worker counts and channel buffer sizes are set in `config.json`.

## How it works

Each PDF passes through the following stages:

1. **Scan:** Find PDF files in the specified directory.
2. **Extract:** Run `pdftotext` to extract text from the configured number of leading pages.
3. **Identify metadata:** Use the configured metadata provider. AI providers return structured metadata; heuristic extraction is used as the fallback.
4. **Generate filename:** Build a sanitized filename from the extracted metadata.
5. **Rename:** Rename the source file safely, avoiding collisions and overwrites.

The stages run concurrently. Bounded channels provide backpressure between stages, while separate worker pools control extraction, metadata processing, and renaming throughput.

## Requirements

- Go (version compatible with the project `go.mod`)
- Poppler utilities, including `pdftotext`
- An API key only if using Gemini or OpenAI metadata extraction

### Install Poppler

On Ubuntu/Debian:

```bash
sudo apt update
sudo apt install poppler-utils
```

Check that it is available:

```bash
pdftotext -v
```

## Build

Clone the repository:

```bash
git clone https://github.com/vilive2/pdf-renamer.git
cd pdf-renamer
```

Build the CLI:

```bash
go build -o pdfrenamer ./cmd/pdfrenamer
```

## Configuration

The application reads `config.json` from the current working directory.

Example configuration:

```json
{
  "workers": {
    "extract": 8,
    "process": 2,
    "rename": 1
  },
  "buffers": {
    "path": 100,
    "content": 10,
    "rename": 100
  },
  "extraction": {
    "max_pages": 5
  },
  "metadata": {
    "provider": "heuristic",
    "api": {
      "model": "YOUR_MODEL_NAME",
      "timeout_seconds": 15
    }
  }
}
```

### Configuration options

| Setting | Description |
|---|---|
| `workers.extract` | Number of PDF text-extraction workers |
| `workers.process` | Number of metadata-processing workers |
| `workers.rename` | Number of file-renaming workers |
| `buffers.path` | Capacity of the channel carrying PDF paths |
| `buffers.content` | Capacity of the channel carrying extracted PDF text |
| `buffers.rename` | Capacity of the channel carrying rename jobs (also determines result-buffer capacity) |
| `extraction.max_pages` | Maximum number of leading pages to extract text from |
| `metadata.provider` | Metadata provider: `heuristic`, `gemini`, or `openai` |
| `metadata.api.model` | Model identifier for the selected AI provider |
| `metadata.api.timeout_seconds` | HTTP request timeout for AI metadata requests |

All worker counts, buffer capacities, and `extraction.max_pages` must be positive integers. For the heuristic provider, the API model and API timeout are not used.

## Metadata providers

### Heuristic provider

Set:

```json
"metadata": {
  "provider": "heuristic",
  "api": {
    "model": "",
    "timeout_seconds": 15
  }
}
```

This mode uses the application's local metadata extraction rules and does not require an API key or an internet connection.

### Google Gemini

Set `metadata.provider` to `gemini` and configure a model available to your Gemini API account:

```json
"metadata": {
  "provider": "gemini",
  "api": {
    "model": "YOUR_GEMINI_MODEL",
    "timeout_seconds": 15
  }
}
```

Set the API key in the environment:

```bash
export GEMINI_API_KEY="your-gemini-api-key"
```

The application sends requests to the Gemini REST API and asks for structured JSON metadata.

### OpenAI

Set `metadata.provider` to `openai` and configure a model that supports the Responses API and the structured output format used by the application:

```json
"metadata": {
  "provider": "openai",
  "api": {
    "model": "YOUR_OPENAI_MODEL",
    "timeout_seconds": 15
  }
}
```

Set the API key in the environment:

```bash
export OPENAI_API_KEY="your-openai-api-key"
```

The application sends requests directly to the OpenAI Responses API and requests metadata in a structured JSON schema.

### Fallback behavior

When Gemini or OpenAI is selected, the AI provider is the primary metadata provider and the local heuristic provider is the fallback. If the API request fails or the returned metadata does not contain a usable title, the application attempts heuristic extraction instead.

API keys should be supplied through environment variables. Do not commit API keys to `config.json`, source code, or version control.

## Run

Run the executable from the project directory so that `config.json` is found:

```bash
./pdfrenamer /path/to/pdf-directory
```

The scanner processes PDF files directly inside the supplied directory; it does not recursively traverse subdirectories.

## Filename format

The generated filename uses the available metadata, following this general format:

```text
Year - Title - Authors.pdf
```

Filename components are sanitized for filesystem use. If metadata is unavailable, the application can retain the original filename rather than generating a misleading name.

If a target filename already exists, the renamer adds a numbered suffix, for example:

```text
2024 - Example Title - A. Author.pdf
2024 - Example Title - A. Author (1).pdf
2024 - Example Title - A. Author (2).pdf
```

The rename operation uses filesystem hard links followed by removal of the source. This avoids replacing an existing destination, but requires hard-link support and source/destination paths on the same filesystem. The application does not use an unsafe overwrite fallback.

## Project structure

```text
pdf-renamer/
├── cmd/
│   └── pdfrenamer/
│       └── main.go
├── internal/
│   ├── config/
│   │   └── config.go
│   ├── extractor/
│   │   └── pdf.go
│   ├── metadata/
│   │   ├── api/
│   │   │   ├── client.go
│   │   │   ├── gemini.go
│   │   │   └── openai.go
│   │   ├── fallback.go
│   │   ├── heuristic.go
│   │   ├── provider.go
│   │   ├── extract.go
│   │   ├── metadata.go
│   │   ├── title.go
│   │   ├── author.go
│   │   ├── year.go
│   │   └── classify.go
│   ├── naming/
│   ├── pipeline/
│   ├── renamer/
│   └── scanner/
├── config.json
└── go.mod
```

## Testing

Run the test suite:

```bash
go test ./...
```

Run tests with the race detector:

```bash
go test -race ./...
```

For a local end-to-end check, create a test directory containing a few PDFs, set `extraction.max_pages` to a small value, select the desired metadata provider, and run the CLI against that directory. For Gemini/OpenAI modes, ensure the corresponding environment variable is set.

## Performance

The concurrent pipeline was benchmarked using a collection of 119 PDFs (112 successfully processed and 7 failed during functional testing).

| Extract / Process / Rename workers | Elapsed time | Memory usage |
|---|---:|---:|
| 1 / 1 / 1 | 135.28 s | 39,072 KB |
| 2 / 2 / 1 | 68.14 s | 39,284 KB |
| 4 / 2 / 1 | 41.18 s | 39,148 KB |
| 8 / 2 / 1 | 37.01 s | 38,600 KB |

The 8 / 2 / 1 configuration was approximately **3.65× faster** than the 1 / 1 / 1 pipeline configuration on this test collection, with memory usage remaining around 39 MB. These measurements are workload- and machine-dependent; they do not establish that the same worker configuration is optimal for every system or PDF collection.

## Limitations

- Text extraction relies on selectable PDF text. Scanned/image-only PDFs require OCR, which is not currently included.
- Only the first configured number of pages are used for metadata extraction.
- Directory scanning is non-recursive.
- AI metadata extraction requires network access, a valid provider API key, and a model available to the account.
- AI provider usage may incur charges according to the provider's pricing.
- Safe renaming depends on filesystem hard-link support.

## License

Add the license applicable to this repository here.
