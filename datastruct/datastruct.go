package datastruct

type QueryParams struct {
	Name       string `json:"name"`
	TelD       string `json:"tel_d"`
	Fax        string `json:"fax"`
	NameCN     string `json:"name_cn"`
	TelN       string `json:"tel_n"`
	Email      string `json:"email"`
	CaseID     string `json:"case_id"`
	Title      string `json:"title"`
	TelM       string `json:"tel_m"`
	Agent      string `json:"agent"`
	ACDGroup   string `json:"acd_group"`
	Media      string `json:"media"`
	CallerID   string `json:"caller_id"`
	DateFrom   string `json:"date_from"`
	DateTo     string `json:"date_end"`
	WrapupCode string `json:"wrapup_code"`
	CallID     string `json:"call_id"`
}

type AdvancedQueryParams struct {
	Title    string `json:"title"`
	Name     string `json:"name"`
	NameCN   string `json:"name_cn"`
	Email    string `json:"email"`
	DateFrom string `json:"date_from"`
	TimeFrom string `json:"time_from"`
	DateEnd  string `json:"date_end"`
	TimeEnd  string `json:"time_end"`
	Agent    string `json:"agent"`
	DIR      string `json:"dir"`
	CallerID string `json:"caller_id"`
	CaseID   string `json:"case_id"`
	Language string `json:"language"`
}

type CallInfo struct {
	CallID       string `json:"call_id"`
	CallDateTime string `json:"call_date_time"`
	DIR          string `json:"dir"`
	Agent        string `json:"agent"`
	CallerID     string `json:"caller_id"`
	CaseID       string `json:"case_id"`
	Title        string `json:"title"`
	NameCN       string `json:"name_cn"`
	TelM         string `json:"tel_m"`
	TelN         string `json:"tel_n"`
	TelD         string `json:"tel_d"`
	Fax          string `json:"fax"`
	Email        string `json:"email"`
	ACDGroup     string `json:"acd_group"`
	Language     string `json:"language"`
	CaseIDOld    string `json:"case_id_old"`
	Name         string `json:"name"`
	Media        string `json:"media"`
	WrapupCode   string `json:"wrapup_code"`
}
