package response

type SearchByNINResponse struct {
	Return SearchResponseDemo `json:"return"`
}

type SearchResponseDemo struct {
	Data          []DemoData `json:"data"`
	ReturnMessage string     `json:"returnMessage"`
}

type DemoData struct {
	NIN         string `json:"nin"`
	FirstName   string `json:"firstname"`
	MiddleName  string `json:"middlename"`
	Surname     string `json:"surname"`
	TelephoneNo string `json:"telephoneno"`
	BirthDate   string `json:"birthdate"`
	Gender      string `json:"gender"`
	Photo       string `json:"photo"`
}
