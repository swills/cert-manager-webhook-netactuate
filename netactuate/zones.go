package netactuate

// ZoneSummary identifies a DNS zone and its default TTL.
type ZoneSummary struct {
	Name string `json:"name"`
	Type string `json:"type"`
	ID   int    `json:"id"`
	TTL  int    `json:"ttl"`
}

// ZoneList contains the zones visible to the authenticated account.
type ZoneList struct {
	Result  string        `json:"result"`
	Message string        `json:"message"`
	Data    []ZoneSummary `json:"data"`
	Code    int           `json:"code"`
}
