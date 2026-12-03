package metadata

type Provider interface {
	Extract(text string) (Metadata, error)
}
