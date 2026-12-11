package main

// EV / EVType — standalone ledger assets used by the demo (not part of the Battery aggregate; separate from the main model in types.go)

type EVType struct {
	ID             string `json:"id"`
	UniversalID    string `json:"universalId"`
	Code           string `json:"code"`
	Description    string `json:"description"`
	Model          string `json:"model"`
	Year           string `json:"year"`
	ManufacturerID string `json:"manufacturerId"`
	DocType        string `json:"docType"`
}

type EV struct {
	ID             string `json:"id"`
	ExternalID     string `json:"externalId"`
	UniversalID    string `json:"universalId"`
	TypeID         string `json:"typeId"`
	ManufacturerID string `json:"manufacturerId"`
	BatteryID      string `json:"batteryId"`
	OwnerID        string `json:"ownerId"`
	Status         string `json:"status"`
	CreatedAt      string `json:"createdAt"`
	UpdatedAt      string `json:"updatedAt"`
	DocType        string `json:"docType"`
}
