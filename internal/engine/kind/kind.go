package kind

type Import string

const (
	Static          Import = "static"
	DynamicLiteral  Import = "dynamic_literal"
	DynamicComputed Import = "dynamic_computed"
	Fallback        Import = "fallback"
)
