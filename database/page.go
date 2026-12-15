package database

import "fmt"

type PageReq struct {
	Limit  int
	Offset int
}

func (pr *PageReq) sqlQuery() string {
	if pr == nil {
		return ""
	}

	if pr.Limit < 0 {
		return ""
	}
	if pr.Offset < 0 {
		pr.Offset = 0
	}
	// lack of sanitization is safe here since the untrusted
	// data can only be integers
	return fmt.Sprintf(" LIMIT %d OFFSET %d", pr.Limit, pr.Offset)
}
