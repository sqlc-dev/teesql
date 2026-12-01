package ast

// Script is the root AST node representing a T-SQL script.
type Script struct {
	Fragment
	Batches []*Batch `json:"Batches,omitempty"`
	// TrailingGoCount is the number of GO batch separators that follow the
	// last non-empty batch.
	TrailingGoCount int `json:"TrailingGoCount"`
}

func (*Script) node() {}
