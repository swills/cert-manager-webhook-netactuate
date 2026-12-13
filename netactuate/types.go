package netactuate

// DNSRecordPostResponseData describes a newly created DNS record.
type DNSRecordPostResponseData struct {
	ZoneType string `json:"type"`
	Name     string `json:"name"`
	Content  string `json:"content"`
	DomainID int    `json:"domain_id"`
	TTL      int    `json:"ttl"`
	ID       int    `json:"id"`
}

// DNSRecordPostResponse holds the result of a record creation request.
type DNSRecordPostResponse struct {
	Result string                    `json:"result"`
	Data   DNSRecordPostResponseData `json:"data"`
	Code   int                       `json:"code"`
}

// DNSRecord identifies a record within a zone.
type DNSRecord struct {
	Name       string `json:"name"`
	RecordType string `json:"type"`
	Content    string `json:"content"`
	ID         int    `json:"id"`
	TTL        int    `json:"ttl"`
}

// DNSRecordListResponse contains the records returned for a domain.
type DNSRecordListResponse struct {
	Result  string      `json:"result"`
	Message string      `json:"message"`
	Data    []DNSRecord `json:"data"`
	Code    int         `json:"code"`
}
