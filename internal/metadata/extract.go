package metadata

func Extract(text string) Metadata {
	return Metadata{
		Title:   ExtractTitle(text),
		Authors: ExtractAuthors(text),
		Year:    ExtractYear(text),
		Type:    ClassifyDocument(text),
	}
}
