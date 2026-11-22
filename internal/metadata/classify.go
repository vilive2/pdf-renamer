package metadata

import (
	"strings"
)

var paperIndicators = []string{
	"abstract",
	"doi",
	"arxiv",
	"references",
	"bibliography",
	"journal of",
	"proceedings of",
}

var bookIndicators = []string{
	"isbn",
	"table of contents",
	"contents",
	"chapter 1",
	"first edition",
	"second edition",
	"publisher",
}

func ClassifyDocument(text string) DocumentType {
	lower := strings.ToLower(text)

	paperScore := 0
	bookScore := 0

	for _, indicator := range paperIndicators {
		if strings.Contains(lower, indicator) {
			paperScore++
		}
	}

	for _, indicator := range bookIndicators {
		if strings.Contains(lower, indicator) {
			bookScore++
		}
	}

	if paperScore > bookScore && paperScore > 0 {
		return ResearchPaper
	}

	if bookScore > paperScore && bookScore > 0 {
		return Book
	}

	return Unknown
}
