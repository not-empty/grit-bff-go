package models

type BulkPayload struct {
	IDs []string `json:"ids" validate:"required"`
}

type SelectRaw struct {
	Query  string `json:"query"`
	Params any    `json:"params"`
}
