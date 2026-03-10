package entities

import (
	"time"

	vo "github.com/victorotene80/core_banking/internal/domain/valueobjects"
)

type NextOfKin struct {
	id              string
	customerID      string
	fullName        string
	relationship    string
	phone           *vo.Phone
	email           *vo.Email
	percentageShare vo.PercentageShare
	createdAt       time.Time
	updatedAt       time.Time
}

func NewNextOfKin(id, customerID, fullName, relationship string, share vo.PercentageShare) *NextOfKin {
	now := time.Now().UTC()
	return &NextOfKin{
		id: id, customerID: customerID,
		fullName: fullName, relationship: relationship,
		percentageShare: share,
		createdAt:       now, updatedAt: now,
	}
}

func (n *NextOfKin) ID() string                          { return n.id }
func (n *NextOfKin) CustomerID() string                  { return n.customerID }
func (n *NextOfKin) FullName() string                    { return n.fullName }
func (n *NextOfKin) Relationship() string                { return n.relationship }
func (n *NextOfKin) PercentageShare() vo.PercentageShare { return n.percentageShare }
func (n *NextOfKin) Phone() *vo.Phone                    { return n.phone }
func (n *NextOfKin) Email() *vo.Email                    { return n.email }

func (n *NextOfKin) SetContact(phone *vo.Phone, email *vo.Email) {
	n.phone = phone
	n.email = email
	n.updatedAt = time.Now().UTC()
}
