package metadata

type DocumentType string

const (
	Book          DocumentType = "Book"
	ResearchPaper DocumentType = "Research Paper"
	Unknown       DocumentType = "Unknown"
)

type Metadata struct {
	Title   string
	Authors string
	Year    string
	Type    DocumentType
}
