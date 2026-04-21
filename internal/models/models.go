package models

type ClassificationResult struct {
	Semantic   []string `json:"semantic"`
	Episodic   []string `json:"episodic"`
	Procedural []string `json:"procedural"`
	Discard    []string `json:"discard"`
}

func (r ClassificationResult) TotalKept() int {
	return len(r.Semantic) + len(r.Episodic) + len(r.Procedural)
}

type CaptureKind string

const (
	CaptureKindAgent   CaptureKind = "agent"
	CaptureKindProject CaptureKind = "project"
)

type CaptureFile struct {
	Kind        CaptureKind
	Name        string
	CapturePath string
	MemoryDir   string
	Content     string
}

type SyncSummary struct {
	AgentsProcessed   int
	ProjectsProcessed int
	SemanticEntries   int
	EpisodicEntries   int
	ProceduralEntries int
	ArchivedCaptures  []string
}
