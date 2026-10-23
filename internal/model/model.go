package model

type Metadata struct {
	Id          string
	Hash        string
	SizeBytes   int64
	ContentType string
}

type Ref struct {
	Name   string
	Target string
}
