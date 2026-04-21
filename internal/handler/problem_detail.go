package handler

// problemDetail follows RFC 7807 — Problem Details for HTTP APIs.
// Consistent, machine-readable error responses across all endpoints.
type problemDetail struct {
	Type   string `json:"type"`
	Title  string `json:"title"`
	Status int    `json:"status"`
	Detail string `json:"detail"`
}

func newProblem(typ, title string, status int, detail string) problemDetail {
	return problemDetail{
		Type:   typ,
		Title:  title,
		Status: status,
		Detail: detail,
	}
}

func newValidationProblem(detail string) problemDetail {
	return newProblem(
		"urn:wex:error:validation-failed",
		"Validation Failed",
		400,
		detail,
	)
}
