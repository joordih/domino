package coverage

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

type Edge struct {
	TestFile   string
	SourceFile string
	Confidence float64
	Evidence   []string
	TestID     string
}

type Report struct {
	Edges     []Edge
	Timestamp time.Time
	Format    string
}

type MappingConfig struct {
	Mappings []MappingEntry `yaml:"mappings"`
}

type MappingEntry struct {
	TestID string   `yaml:"test-id"`
	Files  []string `yaml:"files"`
}

func Load(path string) (*Report, error) {
	base := filepath.Base(path)
	switch {
	case strings.HasSuffix(path, ".info"), strings.Contains(base, "lcov"):
		return loadLCOV(path)
	case strings.HasSuffix(path, ".json"):
		return loadIstanbul(path)
	case strings.HasSuffix(path, ".xml"):
		return loadCobertura(path)
	default:
		return loadCoverProfile(path, "")
	}
}

func Ingest(format, testID, path string) (*Report, error) {
	switch format {
	case "go", "coverprofile":
		return loadCoverProfile(path, testID)
	case "lcov":
		return loadLCOVWithTestID(path, testID)
	case "istanbul":
		return loadIstanbulWithTestID(path, testID)
	case "cobertura":
		return loadCoberturaWithTestID(path, testID)
	default:
		return Load(path)
	}
}

func LoadMapping(path string) (*MappingConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var cfg MappingConfig
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func ApplyMapping(cfg *MappingConfig) []Edge {
	var edges []Edge
	for _, m := range cfg.Mappings {
		for _, f := range m.Files {
			edges = append(edges, Edge{
				TestFile:   m.TestID,
				SourceFile: filepath.ToSlash(f),
				Confidence: 0.95,
				Evidence:   []string{"coverage:manifest", "coverage:test-id:" + m.TestID},
				TestID:     m.TestID,
			})
		}
	}
	return edges
}

func loadCoverProfile(path, testID string) (*Report, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	r := &Report{Format: "coverprofile", Timestamp: time.Now()}
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "mode:") {
			continue
		}
		parts := strings.Fields(line)
		if len(parts) < 2 {
			continue
		}
		count, _ := strconv.Atoi(parts[len(parts)-1])
		if count <= 0 {
			continue
		}
		source := filepath.ToSlash(parts[0])
		testFile := testID
		if testFile == "" {
			testFile = strings.TrimSuffix(source, ".go") + "_test.go"
		}
		evidence := []string{"coverage:go_coverprofile"}
		if testID != "" {
			evidence = append(evidence, "coverage:test-id:"+testID)
		}
		r.Edges = append(r.Edges, Edge{
			TestFile:   testFile,
			SourceFile: source,
			Confidence: 0.95,
			Evidence:   evidence,
			TestID:     testID,
		})
	}
	return r, scanner.Err()
}

func loadLCOV(path string) (*Report, error) {
	return loadLCOVWithTestID(path, "")
}

func loadLCOVWithTestID(path, testID string) (*Report, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	r := &Report{Format: "lcov", Timestamp: time.Now()}
	if testID != "" {
		return loadLCOVPartitioned(string(data), testID, r)
	}
	var currentSource string
	testHits := make(map[string]map[string]bool)
	for _, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(line, "SF:") {
			currentSource = filepath.ToSlash(strings.TrimPrefix(line, "SF:"))
			if testHits[currentSource] == nil {
				testHits[currentSource] = make(map[string]bool)
			}
			continue
		}
		if strings.HasPrefix(line, "TN:") {
			testName := strings.TrimPrefix(line, "TN:")
			if currentSource != "" && testName != "" {
				testHits[currentSource][testName] = true
			}
		}
	}
	for source, tests := range testHits {
		for test := range tests {
			r.Edges = append(r.Edges, Edge{
				TestFile:   guessTestFile(test),
				SourceFile: source,
				Confidence: 0.85,
				Evidence:   []string{"coverage:lcov_tn"},
				TestID:     test,
			})
		}
	}
	if len(r.Edges) == 0 {
		for _, e := range parseLCOVHeuristic(string(data)) {
			r.Edges = append(r.Edges, e)
		}
	}
	return r, nil
}

func loadLCOVPartitioned(content, testID string, r *Report) (*Report, error) {
	var currentSource string
	for _, line := range strings.Split(content, "\n") {
		if strings.HasPrefix(line, "SF:") {
			currentSource = filepath.ToSlash(strings.TrimPrefix(line, "SF:"))
			continue
		}
		if strings.HasPrefix(line, "end_of_record") && currentSource != "" {
			r.Edges = append(r.Edges, Edge{
				TestFile:   testID,
				SourceFile: currentSource,
				Confidence: 0.95,
				Evidence:   []string{"coverage:lcov_partitioned", "coverage:test-id:" + testID},
				TestID:     testID,
			})
			currentSource = ""
		}
	}
	return r, nil
}

func parseLCOVHeuristic(content string) []Edge {
	var edges []Edge
	var currentSource string
	for _, line := range strings.Split(content, "\n") {
		if strings.HasPrefix(line, "SF:") {
			currentSource = filepath.ToSlash(strings.TrimPrefix(line, "SF:"))
			continue
		}
		if strings.HasPrefix(line, "end_of_record") && currentSource != "" {
			testFile := inferTestForSource(currentSource)
			edges = append(edges, Edge{
				TestFile:   testFile,
				SourceFile: currentSource,
				Confidence: 0.6,
				Evidence:   []string{"coverage:heuristic_name_match"},
			})
			currentSource = ""
		}
	}
	return edges
}

func loadIstanbul(path string) (*Report, error) {
	return loadIstanbulWithTestID(path, "")
}

func loadIstanbulWithTestID(path, testID string) (*Report, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var raw map[string]interface{}
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, err
	}
	r := &Report{Format: "istanbul", Timestamp: time.Now()}
	for file := range raw {
		if strings.HasPrefix(file, "_") {
			continue
		}
		tf := testID
		if tf == "" {
			tf = inferTestForSource(filepath.ToSlash(file))
		}
		evidence := []string{"coverage:istanbul"}
		if testID != "" {
			evidence = append(evidence, "coverage:test-id:"+testID)
		}
		r.Edges = append(r.Edges, Edge{
			TestFile:   tf,
			SourceFile: filepath.ToSlash(file),
			Confidence: 0.9,
			Evidence:   evidence,
			TestID:     testID,
		})
	}
	return r, nil
}

func loadCobertura(path string) (*Report, error) {
	return loadCoberturaWithTestID(path, "")
}

func loadCoberturaWithTestID(path, testID string) (*Report, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	r := &Report{Format: "cobertura", Timestamp: time.Now()}
	content := string(data)
	for _, part := range strings.Split(content, `filename="`) {
		if idx := strings.Index(part, `"`); idx > 0 {
			file := filepath.ToSlash(part[:idx])
			tf := testID
			if tf == "" {
				tf = inferTestForSource(file)
			}
			r.Edges = append(r.Edges, Edge{
				TestFile:   tf,
				SourceFile: file,
				Confidence: 0.9,
				Evidence:   []string{"coverage:cobertura"},
				TestID:     testID,
			})
		}
	}
	return r, nil
}

func inferTestForSource(source string) string {
	base := strings.TrimSuffix(filepath.Base(source), filepath.Ext(source))
	dir := filepath.Dir(source)
	return filepath.ToSlash(filepath.Join(dir, base+".test.ts"))
}

func guessTestFile(name string) string {
	if strings.HasSuffix(name, ".ts") || strings.HasSuffix(name, ".go") {
		return filepath.ToSlash(name)
	}
	return filepath.ToSlash(name + ".test.ts")
}

func ApplyToGraph(edges []Edge) map[string][]string {
	covers := make(map[string][]string)
	for _, e := range edges {
		covers[e.SourceFile] = append(covers[e.SourceFile], e.TestFile)
	}
	return covers
}

func FilterTests(static, dynamic []string) []string {
	dynSet := make(map[string]bool)
	for _, t := range dynamic {
		dynSet[t] = true
	}
	var result []string
	for _, t := range static {
		if dynSet[t] {
			result = append(result, t)
		}
	}
	return result
}

func IsStale(timestamp time.Time, maxAge time.Duration) bool {
	if timestamp.IsZero() {
		return true
	}
	if maxAge <= 0 {
		return false
	}
	return time.Since(timestamp) > maxAge
}
