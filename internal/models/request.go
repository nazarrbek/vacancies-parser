package models

type ParseRequest struct {
	Keywords     []string `json:"keywords"`
	Area         int      `json:"area"`
	Pages        int      `json:"pages"`
	PerPage      int      `json:"per_page"`
	SendTelegram bool     `json:"send_telegram"`
}
