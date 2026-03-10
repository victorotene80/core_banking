package enums

type IDDocType string

const (
	DocNIN             IDDocType = "nin"
	DocBVN             IDDocType = "bvn"
	DocPassport        IDDocType = "passport"
	DocNationalID      IDDocType = "national_id"
	DocDriversLicense  IDDocType = "drivers_license"
	DocVotersCard      IDDocType = "voters_card"
	DocResidencePermit IDDocType = "residence_permit"
	DocOther           IDDocType = "other"
)
