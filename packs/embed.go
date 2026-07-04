package packsdata

import "embed"

//go:embed typescript/* go/* javascript/* python/* java/* lua/*
var FS embed.FS
