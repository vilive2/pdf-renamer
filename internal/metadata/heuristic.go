package metadata

type HeuristicProvider struct{}

func NewHeuristicProvider() *HeuristicProvider {
	return &HeuristicProvider{}
}

func (p *HeuristicProvider) Extract(text string) (Metadata, error) {
	return Extract(text), nil
}
