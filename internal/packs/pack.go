package packs

type Pack struct {
	Name        string            `yaml:"name"`
	Extensions  []string          `yaml:"extensions"`
	Shebang     string            `yaml:"shebang,omitempty"`
	Grammar     string            `yaml:"grammar,omitempty"`
	Parser      string            `yaml:"parser,omitempty"`
	Queries     QueryFiles        `yaml:"queries,omitempty"`
	Resolve     ResolveConfig     `yaml:"resolve,omitempty"`
	Tests       TestConfig        `yaml:"tests,omitempty"`
	Patterns    PatternConfig     `yaml:"patterns,omitempty"`
	RuntimeHints []RuntimeHint    `yaml:"runtime_hints,omitempty"`
	Dir         string            `yaml:"-"`
}

type QueryFiles struct {
	Imports string `yaml:"imports"`
	Symbols string `yaml:"symbols"`
}

type ResolveConfig struct {
	Manifests       []ManifestRef   `yaml:"manifests"`
	Pipeline          []PipelineStep  `yaml:"pipeline"`
	ProbeExtensions   []string        `yaml:"probe_extensions"`
}

type ManifestRef struct {
	File    string            `yaml:"file"`
	Parser  string            `yaml:"parser,omitempty"`
	Extract map[string]string `yaml:"extract"`
}

type PipelineStep map[string]PipelineOpts

type PipelineOpts struct {
	Source     string   `yaml:"source,omitempty"`
	Roots      []string `yaml:"roots,omitempty"`
	Boundaries []string `yaml:"boundaries,omitempty"`
	Pattern    string   `yaml:"pattern,omitempty"`
	Classify   string   `yaml:"classify,omitempty"`
	Then       []string `yaml:"then,omitempty"`
}

type TestConfig struct {
	Patterns []string `yaml:"patterns"`
}

type PatternConfig struct {
	Imports []ImportPattern `yaml:"imports"`
	Exports []ExportPattern `yaml:"exports"`
}

type ImportPattern struct {
	Regex          string  `yaml:"regex"`
	Group          int     `yaml:"group"`
	Kind           string  `yaml:"kind"`
	SymbolGroup    int     `yaml:"symbol_group,omitempty"`
	ConfidenceHint string  `yaml:"confidence_hint,omitempty"`
}

type ExportPattern struct {
	Regex string `yaml:"regex"`
	Group int    `yaml:"group"`
}

type RuntimeHint struct {
	File   string `yaml:"file"`
	Line   int    `yaml:"line,omitempty"`
	Hint   string `yaml:"hint"`
	Target string `yaml:"target,omitempty"`
}
