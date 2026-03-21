package valueobjects

import "fmt"

type ActorType string

const (
	ActorTypeCustomer ActorType = "customer"
	ActorTypeAdmin    ActorType = "admin"
	ActorTypeSystem   ActorType = "system"
)

type Actor struct {
	actorType ActorType
	id        *string
}

func NewActor(actorType ActorType, id *string) (Actor, error) {
	switch actorType {
	case ActorTypeCustomer, ActorTypeAdmin, ActorTypeSystem:
	default:
		return Actor{}, fmt.Errorf("invalid actor type: %s", actorType)
	}

	if actorType != ActorTypeSystem && (id == nil || *id == "") {
		return Actor{}, fmt.Errorf("%s actor requires id", actorType)
	}

	return Actor{
		actorType: actorType,
		id:        id,
	}, nil
}

func (a Actor) Type() ActorType   { return a.actorType }
func (a Actor) ID() *string       { return a.id }
func (a Actor) IsSystem() bool    { return a.actorType == ActorTypeSystem }
func (a Actor) IsAdmin() bool     { return a.actorType == ActorTypeAdmin }
func (a Actor) IsCustomer() bool  { return a.actorType == ActorTypeCustomer }