package response

type BVNVerificationResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    struct {
		VerificationStatus string `json:"verificationStatus"`
		Response           struct {
			FirstName   string `json:"firstName"`
			MiddleName  string `json:"middleName"`
			LastName    string `json:"lastName"`
			Gender      string `json:"gender"`
			DateOfBirth string `json:"dateOfBirth"`
			PhoneNo     string `json:"phoneNo"`
			PixBase64   string `json:"pixBase64"`
		} `json:"response"`
	} `json:"data"`
}