package models

type Publisher struct {
	Id      int64  `json:"id"`
	Name    string `json:"name"`
	Country string `json:"country"`
	Meta
}

// TableName returns the SQL table that holds this resource.
func (Publisher) TableName() string { return "publishers" }

// IDField returns the primary key column name.
func (Publisher) IDField() string { return "id" }

// FilterFieldMap declares which API filter names are allowed and how they
// translate to actual SQL columns. Anything not in this map is rejected by
// the filter parser — this is the model's API contract.
func (Publisher) FilterFieldMap() map[string]string {
	return map[string]string{
		"id":      "publishers.id",
		"name":    "publishers.name",
		"country": "publishers.state",
	}
}

// PublisherArgs carries every parameter a request can supply for Author
// endpoints. Embedding RequestCommons gives us paging/sorting/filtering for
// free; resource-specific flags go below.
type PublisherArgs struct {
	RequestCommons
}

// PublisherBody and PublishersBody are the JSON envelopes for single and list
// responses respectively. We always wrap the resource(s) in a named field
// alongside an `included` block so the response shape is predictable across
// endpoints.
type PublisherBody struct {
	Publisher *Publisher `json:"publisher"`
	Included  Included   `json:"included"`
}

type PublishersBody struct {
	Publishers []*Publisher `json:"authors"`
	Included   Included     `json:"included"`
	Pagination Pagination   `json:"pagination"`
}
